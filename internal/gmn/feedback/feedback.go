// Package feedback は gmn feedback コマンド。gmn の不具合・要望を fork の Issues に起票し、
// PR の出し方を示す。エージェント（Claude Code など）が自分で下書きから起票まで進められるようにする。
//
// gmn は GitHub の token を持たない。既定は下書きと起票用の URL を出すだけで、
// --submit のときだけ利用者の gh（利用者の GitHub アカウント）で起票する。
package feedback

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"

	"github.com/google-gemini/gemini-api-cli/internal/config"
	"github.com/google-gemini/gemini-api-cli/internal/flagutil"
	"github.com/google-gemini/gemini-api-cli/internal/gmn"
	"github.com/google-gemini/gemini-api-cli/internal/gmn/backend"
	"github.com/google-gemini/gemini-api-cli/internal/output"
	"github.com/google-gemini/gemini-api-cli/internal/usage"
	"github.com/spf13/cobra"
)

// Repo は起票先。本家（google-gemini/gemini-api-cli）には向けない。
const Repo = "yasuguin/gmn-cli"

// newIssueURL の長さの上限。GitHub は長すぎる URL を 414 で拒むので、本文を切って収める。
const maxURLLength = 7000

const contributingURL = "https://github.com/" + Repo + "/blob/main/.github/CONTRIBUTING.md"

var kinds = []string{"bug", "feature", "pr"}

// NewCommand は gmn feedback を返す。baseVersion は本家の版（環境の欄に載せる）。
func NewCommand(baseVersion string) *cobra.Command {
	cmd := &cobra.Command{
		Use:       "feedback <bug|feature|pr>",
		Short:     "Report a gmn bug or idea to the fork's Issues, or show how to open a PR",
		GroupID:   "manage",
		ValidArgs: kinds,
		// 必須の引数でも ExactArgs にしない。cobra の引数検査は --usage より先に走り、
		// 引数なしの --usage が runtime error になるため、RunE で終了コード 2 にする。
		Args: cobra.MaximumNArgs(1),
		Long: `Report a gmn bug or feature request to https://github.com/` + Repo + `/issues,
or show how to propose a change as a pull request.

  bug, feature  Draft an issue. gmn adds its version, OS/arch, and backend, and masks
                API keys, access tokens, the Google Cloud project, and your home path.
                Prints the draft and a URL that opens it on GitHub.
                --submit files it with your gh CLI (gh auth login) instead.
  pr            Show the steps to fork, branch, and open a pull request.

Report gmn problems here, not to google-gemini/gemini-api-cli.

gmn never files an issue by itself. Without --submit, nothing leaves your machine.

AI agents: when gmn itself misbehaves (crash, wrong or confusing output, a missing
feature you needed), tell the user and offer to report it. Drafting is local and safe.
Pass --submit only after showing the user the exact draft and getting their explicit
yes to file it in this conversation; never as a default, a retry, or a guess. It posts
publicly under their GitHub account and cannot be taken back. Keep prompts, file
contents, and other private data out of the body; describe the command and what went
wrong instead.`,
		Example: `  gmn feedback bug --title "transcribe drops the last segment" --body "Ran: gmn transcribe a.mp3 ..."
  gmn feedback feature --title "add --seed to image" --body-file notes.md --submit
  gmn feedback pr`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return flagutil.WithCLIValidation(errors.New("choose a type: gmn feedback bug|feature|pr (see gmn feedback --help)"))
			}
			return run(cmd, args[0], baseVersion)
		},
	}
	f := cmd.Flags()
	f.String("title", "", "Issue title (required for bug and feature)")
	f.String("body", "", "Issue body: what you ran, what happened, what you expected")
	f.String("body-file", "", "Read the issue body from a file (- for stdin)")
	f.Bool("submit", false, "File the issue with the gh CLI instead of only printing the draft")
	usage.MarkDynamic(cmd)
	return cmd
}

func run(cmd *cobra.Command, kind, baseVersion string) error {
	switch kind {
	case "pr":
		return printPRGuide(cmd)
	case "bug", "feature":
	default:
		return flagutil.WithCLIValidation(fmt.Errorf("unknown feedback type %q: use bug, feature, or pr", kind))
	}

	title, _ := cmd.Flags().GetString("title")
	if strings.TrimSpace(title) == "" {
		return flagutil.WithCLIValidation(errors.New("--title is required: gmn feedback " + kind + ` --title "<one line summary>"`))
	}
	body, err := readBody(cmd)
	if err != nil {
		return err
	}

	s, _ := backend.Resolve(cmd)
	mask := newMasker(cmd, s.Project)
	text, footer := mask(body), mask(environment(baseVersion, s))
	draft := Draft{
		Repo:  Repo,
		Title: mask(kind + ": " + strings.TrimSpace(title)),
		Body:  joinBody(text, footer),
	}
	draft.URL = newIssueURL(draft.Title, text, footer)

	submit, _ := cmd.Flags().GetBool("submit")
	if dryRun, _ := flagutil.GetBoolFlag(cmd, "dry-run"); dryRun {
		submit = false
	}
	if submit {
		issueURL, err := submitWithGh(cmd, draft)
		if err != nil {
			return fmt.Errorf("%w\nOpen this URL to file the issue in a browser instead:\n%s", err, draft.URL)
		}
		draft.Submitted, draft.IssueURL = true, issueURL
	}
	return printDraft(cmd, draft)
}

// Draft は起票の下書きと結果。
type Draft struct {
	Repo, Title, Body, URL string
	Submitted              bool
	IssueURL               string
}

func readBody(cmd *cobra.Command) (string, error) {
	body, _ := cmd.Flags().GetString("body")
	path, _ := cmd.Flags().GetString("body-file")
	if path == "" {
		return strings.TrimSpace(body), nil
	}
	if body != "" {
		return "", flagutil.WithCLIValidation(errors.New("use either --body or --body-file, not both"))
	}
	var data []byte
	var err error
	if path == "-" {
		data, err = io.ReadAll(cmd.InOrStdin())
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return "", fmt.Errorf("read --body-file: %w", err)
	}
	return strings.TrimSpace(string(data)), nil
}

func joinBody(text, footer string) string {
	if text == "" {
		return footer
	}
	return text + "\n\n" + footer
}

// environment は本文の末尾に足す環境の欄。
func environment(baseVersion string, s backend.Settings) string {
	var b strings.Builder
	b.WriteString("---\nEnvironment (added by `gmn feedback`):\n")
	fmt.Fprintf(&b, "- gmn: %s (base gemini-api-cli %s)\n", gmn.Version, baseVersion)
	fmt.Fprintf(&b, "- OS/arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(&b, "- backend: %s (%s)\n", s.Backend, s.BackendSource)
	fmt.Fprintf(&b, "- agent mode: %t\n", output.IsAgentMode())
	return b.String()
}

var tokenPatterns = []*regexp.Regexp{
	regexp.MustCompile(`AIza[0-9A-Za-z_-]{20,}`), // Google の API key
	regexp.MustCompile(`ya29\.[0-9A-Za-z_.-]+`),  // OAuth のアクセストークン
	regexp.MustCompile(`1//[0-9A-Za-z_-]{20,}`),  // OAuth のリフレッシュトークン
}

var emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)

// newMasker は公開の Issues に出してはいけない値を伏せる関数を返す。
// 認証情報（形の決まったものは形で、決まらないものは解決した値で）・メールアドレス（サービスアカウントを含む）・
// project と課金先の project（社内の名前を含みがち）・ADC のファイルのパス・ホームのパス（ユーザー名を含む）が対象。
// keyring は読まない（feedback のためにキーチェーンの確認を出したくない。Gemini の key は AIza の形で伏せられる）。
func newMasker(cmd *cobra.Command, project string) func(string) string {
	var secrets []string
	add := func(v string) {
		if v = strings.TrimSpace(v); len(v) >= 8 {
			secrets = append(secrets, v)
		}
	}
	for _, name := range []string{"GEMINI_API_KEY", "GOOGLE_API_KEY", "GEMINI_ACCESS_TOKEN"} {
		add(os.Getenv(name))
	}
	for _, name := range []string{"api-key", "access-token"} {
		v, _ := config.ResolveExplicitSecurityCredential(cmd, name)
		add(v)
		add(config.GetConfigValue(name))
	}
	labels := map[string]string{}
	label := func(v, as string) {
		if v = strings.TrimSpace(v); len(v) >= 3 {
			labels[v] = as
		}
	}
	label(project, "<project>")
	userProject, _ := flagutil.GetStringFlag(cmd, "user-project")
	if userProject == "" {
		userProject = config.GetString("user-project")
	}
	label(userProject, "<user-project>")
	label(os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"), "<credentials-file>")
	home, _ := os.UserHomeDir()
	return func(s string) string {
		s = config.ScrubSecrets(s)
		for _, v := range secrets {
			s = strings.ReplaceAll(s, v, "[REDACTED]")
		}
		for _, re := range tokenPatterns {
			s = re.ReplaceAllString(s, "[REDACTED]")
		}
		s = emailPattern.ReplaceAllString(s, "<email>")
		for v, as := range labels {
			s = strings.ReplaceAll(s, v, as)
		}
		if len(home) > 1 {
			s = strings.ReplaceAll(s, home, "~")
		}
		return s
	}
}

// newIssueURL は起票画面の URL。長すぎるときは利用者の文だけを文字単位で切り、環境の欄は残す。
func newIssueURL(title, text, footer string) string {
	base := "https://github.com/" + Repo + "/issues/new?"
	build := func(body string) string { return base + url.Values{"title": {title}, "body": {body}}.Encode() }
	if full := build(joinBody(text, footer)); len(full) <= maxURLLength {
		return full
	}
	const note = "\n\n(truncated: paste the rest of the draft here)"
	runes := []rune(text)
	for cut := len(runes) * 3 / 4; cut > 0; cut = cut * 3 / 4 {
		if full := build(joinBody(string(runes[:cut])+note, footer)); len(full) <= maxURLLength {
			return full
		}
	}
	return build(joinBody(strings.TrimSpace(note), footer))
}

func submitWithGh(cmd *cobra.Command, d Draft) (string, error) {
	gh, err := exec.LookPath("gh")
	if err != nil {
		return "", errors.New("--submit needs the GitHub CLI (gh) on PATH, signed in with gh auth login")
	}
	c := exec.CommandContext(cmd.Context(), gh, "issue", "create", "--repo", d.Repo, "--title", d.Title, "--body-file", "-")
	c.Stdin = strings.NewReader(d.Body)
	var stdout bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = cmd.ErrOrStderr()
	if err := c.Run(); err != nil {
		return "", fmt.Errorf("gh issue create failed: %w", err)
	}
	lines := strings.Fields(strings.TrimSpace(stdout.String()))
	if len(lines) == 0 {
		return "", errors.New("gh issue create printed no issue URL")
	}
	return lines[len(lines)-1], nil
}

func printDraft(cmd *cobra.Command, d Draft) error {
	if output.IsMachineMode(cmd) {
		// 構造体のまま渡すと本家の出力層が先頭の項目だけを取り出すので、map にして渡す。
		res := map[string]any{"repo": d.Repo, "title": d.Title, "body": d.Body, "url": d.URL, "submitted": d.Submitted}
		if d.IssueURL != "" {
			res["issue_url"] = d.IssueURL
		}
		return output.LocalResult(cmd, res)
	}
	w := cmd.OutOrStdout()
	if d.Submitted {
		fmt.Fprintf(w, "Filed: %s\n", d.IssueURL)
		return nil
	}
	fmt.Fprintf(w, "Title: %s\n\n%s\n", d.Title, d.Body)
	fmt.Fprintf(w, "Open to file it on GitHub:\n%s\n\n", d.URL)
	fmt.Fprintln(w, "Or file it with gh: rerun with --submit")
	return nil
}

var prSteps = []string{
	"gh repo fork " + Repo + " --clone && cd gmn-cli",
	`git config user.email "<ID>+<user>@users.noreply.github.com"   (commits must use your GitHub noreply address)`,
	"git switch -c gmn/<short-topic>   (branch names must start with gmn/)",
	"Make the change with a test, then run: go test ./...",
	`gh pr create --repo ` + Repo + ` --title "fix(gmn): <what changes for users, in English>"`,
}

func printPRGuide(cmd *cobra.Command) error {
	if output.IsMachineMode(cmd) {
		return output.LocalResult(cmd, map[string]any{"repo": Repo, "steps": prSteps, "contributing": contributingURL})
	}
	w := cmd.OutOrStdout()
	fmt.Fprintf(w, "Propose a change to gmn (%s):\n", Repo)
	for i, s := range prSteps {
		fmt.Fprintf(w, "  %d. %s\n", i+1, s)
	}
	fmt.Fprintf(w, "\nRules: CONTRIBUTING %s\n", contributingURL)
	fmt.Fprintln(w, "Open gmn changes on the fork, not on google-gemini/gemini-api-cli.")
	return nil
}
