package contract_test

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"
)

// gmn feedback の契約。エージェント（Claude Code など）が gmn の不具合や要望を fork の Issues に
// 起票しやすくする。既定は下書きと起票用の URL を出すだけで、--submit のときだけ gh で起票する。

type feedbackResult struct {
	Repo      string `json:"repo"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	URL       string `json:"url"`
	Submitted bool   `json:"submitted"`
	IssueURL  string `json:"issue_url"`
}

func parseFeedback(t *testing.T, stdout string) feedbackResult {
	t.Helper()
	var r feedbackResult
	if err := json.Unmarshal([]byte(stdout), &r); err != nil {
		t.Fatalf("feedback -o json が JSON ではない: %v\n%s", err, stdout)
	}
	return r
}

func TestGmnFeedbackは環境を添えた下書きとfork宛てのURLを出す(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "--no-keyring", "-o", "json",
		"feedback", "bug", "--title", "generate crashes on empty input", "--body", "Steps: run gmn generate ''")
	if result.err != nil {
		t.Fatalf("feedback failed: %v\n%s", result.err, result.stderr)
	}
	r := parseFeedback(t, result.stdout)
	if r.Repo != "yasuguin/gmn-cli" || r.Submitted {
		t.Errorf("repo = %q, submitted = %v", r.Repo, r.Submitted)
	}
	if r.Title != "bug: generate crashes on empty input" {
		t.Errorf("title = %q", r.Title)
	}
	for _, want := range []string{"Steps: run gmn generate ''", "gmn ", runtime.GOOS + "/" + runtime.GOARCH, "backend"} {
		if !strings.Contains(r.Body, want) {
			t.Errorf("body に %q が無い:\n%s", want, r.Body)
		}
	}
	u, err := url.Parse(r.URL)
	if err != nil || u.Host != "github.com" || u.Path != "/yasuguin/gmn-cli/issues/new" {
		t.Fatalf("url = %s", r.URL)
	}
	if u.Query().Get("title") != r.Title || u.Query().Get("body") != r.Body {
		t.Errorf("url の title・body が下書きと違う: %s", r.URL)
	}
	// 本家には向けない
	if strings.Contains(result.stdout, "google-gemini/gemini-api-cli/issues") {
		t.Errorf("本家の Issues を指している:\n%s", result.stdout)
	}
}

func TestGmnFeedbackは秘密とホームのパスを伏せる(t *testing.T) {
	home := t.TempDir()
	key := "AIzaSyD-THIS-IS-A-FAKE-KEY-0123456789abc"
	body := "key " + key + " token ya29.fake-access-token-value path " + filepath.Join(home, "work", "a.png")
	result := runGmn(t, home, map[string]string{"GEMINI_API_KEY": key}, "--no-keyring", "-o", "json",
		"feedback", "bug", "--title", "t", "--body", body)
	if result.err != nil {
		t.Fatalf("feedback failed: %v\n%s", result.err, result.stderr)
	}
	for _, bad := range []string{key, "ya29.fake-access-token-value", home} {
		if strings.Contains(result.stdout, bad) {
			t.Errorf("出力に %q が残っている:\n%s", bad, result.stdout)
		}
	}
	if !strings.Contains(parseFeedback(t, result.stdout).Body, filepath.Join("~", "work", "a.png")) {
		t.Errorf("ホームは ~ に置き換えるはず:\n%s", result.stdout)
	}
}

func TestGmnFeedbackは形の無い認証情報とprojectとメールも伏せる(t *testing.T) {
	home := t.TempDir()
	writeGmnConfig(t, home, "globals:\n  user_project: billing-corp-x\n")
	env := map[string]string{
		"GEMINI_ACCESS_TOKEN":            "opaque-token-0123456789",
		"GMN_PROJECT":                    "corp-secret-proj",
		"GOOGLE_APPLICATION_CREDENTIALS": "/etc/corp/sa-key.json",
	}
	body := "api opaque-api-key-9876543210 token opaque-token-0123456789 project corp-secret-proj " +
		"billing billing-corp-x sa runner@corp-secret-proj.iam.gserviceaccount.com mail alice@example.co.jp cred /etc/corp/sa-key.json"
	result := runGmn(t, home, env, "--no-keyring", "-o", "json", "--api-key", "opaque-api-key-9876543210",
		"feedback", "bug", "--title", "fails on corp-secret-proj", "--body", body)
	if result.err != nil {
		t.Fatalf("feedback failed: %v\n%s", result.err, result.stderr)
	}
	for _, bad := range []string{"opaque-api-key-9876543210", "opaque-token-0123456789", "corp-secret-proj",
		"billing-corp-x", "runner@", "alice@example.co.jp", "/etc/corp/sa-key.json"} {
		if strings.Contains(result.stdout, bad) {
			t.Errorf("出力に %q が残っている:\n%s", bad, result.stdout)
		}
	}
}

func TestGmnFeedbackは長い本文を文字の途中で切らず環境の欄を残す(t *testing.T) {
	body := strings.Repeat("日本語の長い説明です。", 2000)
	result := runGmn(t, t.TempDir(), nil, "--no-keyring", "-o", "json", "feedback", "bug", "--title", "長い", "--body", body)
	if result.err != nil {
		t.Fatalf("feedback failed: %v\n%s", result.err, result.stderr)
	}
	r := parseFeedback(t, result.stdout)
	if len(r.URL) > 8000 {
		t.Errorf("URL が長すぎる: %d", len(r.URL))
	}
	u, err := url.Parse(r.URL)
	if err != nil {
		t.Fatal(err)
	}
	got := u.Query().Get("body")
	if !utf8.ValidString(got) {
		t.Error("URL の本文が UTF-8 として壊れている")
	}
	if !strings.Contains(got, "OS/arch") || !strings.Contains(got, "truncated") {
		t.Errorf("切った本文に環境の欄か切った印が無い:\n%s", got[max(0, len(got)-400):])
	}
	// 下書き（JSON の body）は切らない
	if !strings.Contains(r.Body, body) {
		t.Error("下書きの本文まで切られている")
	}
}

// fakeGh は引数と stdin を記録し、起票した issue の URL を返す偽の gh を置いたディレクトリを返す。
func fakeGh(t *testing.T) (dir, logPath string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("偽の gh は sh で書いている")
	}
	dir = t.TempDir()
	logPath = filepath.Join(dir, "gh.log")
	// Discussion は 2 回呼ぶ（repo と category の ID を引く → createDiscussion）ので、引数で答えを変える。
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" >>" + logPath + "\n" +
		"case \"$*\" in\n" +
		"  *createDiscussion*) echo https://github.com/yasuguin/gmn-cli/discussions/5 ;;\n" +
		"  *discussionCategory*) echo 'R_1 DIC_1' ;;\n" +
		"  *) cat >>" + logPath + "; echo https://github.com/yasuguin/gmn-cli/issues/999 ;;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, logPath
}

func TestGmnFeedbackのsubmitはghでforkに起票する(t *testing.T) {
	dir, logPath := fakeGh(t)
	env := map[string]string{"PATH": dir + string(os.PathListSeparator) + os.Getenv("PATH")}
	result := runGmn(t, t.TempDir(), env, "--no-keyring", "-o", "json",
		"feedback", "feature", "--title", "add --seed", "--body", "please", "--submit")
	if result.err != nil {
		t.Fatalf("feedback --submit failed: %v\n%s", result.err, result.stderr)
	}
	r := parseFeedback(t, result.stdout)
	if !r.Submitted || r.IssueURL != "https://github.com/yasuguin/gmn-cli/issues/999" {
		t.Errorf("submitted = %v, issue_url = %q", r.Submitted, r.IssueURL)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"issue", "create", "--repo", "yasuguin/gmn-cli", "feature: add --seed", "please"} {
		if !strings.Contains(string(log), want) {
			t.Errorf("gh への引数・本文に %q が無い:\n%s", want, log)
		}
	}
}

func TestGmnFeedbackのquestionとideaはDiscussionsに向く(t *testing.T) {
	for kind, category := range map[string]string{"question": "q-a", "idea": "ideas"} {
		result := runGmn(t, t.TempDir(), nil, "--no-keyring", "-o", "json", "feedback", kind, "--title", "how to stream", "--body", "b")
		if result.err != nil {
			t.Fatalf("feedback %s failed: %v\n%s", kind, result.err, result.stderr)
		}
		r := parseFeedback(t, result.stdout)
		u, err := url.Parse(r.URL)
		if err != nil || u.Path != "/yasuguin/gmn-cli/discussions/new" || u.Query().Get("category") != category {
			t.Errorf("%s の url = %s", kind, r.URL)
		}
		// Discussions の題には種類の接頭辞を付けない
		if r.Title != "how to stream" {
			t.Errorf("%s の title = %q", kind, r.Title)
		}
	}
}

func TestGmnFeedbackのquestionのsubmitはghでDiscussionを作る(t *testing.T) {
	dir, logPath := fakeGh(t)
	env := map[string]string{"PATH": dir + string(os.PathListSeparator) + os.Getenv("PATH")}
	result := runGmn(t, t.TempDir(), env, "--no-keyring", "-o", "json", "feedback", "question", "--title", "q", "--body", "b", "--submit")
	if result.err != nil {
		t.Fatalf("feedback question --submit failed: %v\n%s", result.err, result.stderr)
	}
	log, _ := os.ReadFile(logPath)
	for _, want := range []string{"graphql", "createDiscussion", "q-a"} {
		if !strings.Contains(string(log), want) {
			t.Errorf("gh への引数に %q が無い:\n%s", want, log)
		}
	}
	if r := parseFeedback(t, result.stdout); !r.Submitted || r.IssueURL == "" {
		t.Errorf("submitted = %v, url = %q", r.Submitted, r.IssueURL)
	}
}

func TestGmnFeedbackの起票後はお礼と進捗の追い方と支援の導線を出す(t *testing.T) {
	dir, _ := fakeGh(t)
	env := map[string]string{"PATH": dir + string(os.PathListSeparator) + os.Getenv("PATH")}
	result := runGmn(t, t.TempDir(), env, "--no-keyring", "feedback", "bug", "--title", "t", "--submit")
	if result.err != nil {
		t.Fatalf("feedback --submit failed: %v\n%s", result.err, result.stderr)
	}
	for _, want := range []string{"Thanks", "https://github.com/yasuguin/gmn-cli/issues/999", "https://buymeacoffee.com/yasuguin"} {
		if !strings.Contains(result.stdout, want) {
			t.Errorf("起票後の表示に %q が無い:\n%s", want, result.stdout)
		}
	}
}

func TestGmnFeedbackのsubmitはdryRunならghを呼ばない(t *testing.T) {
	dir, logPath := fakeGh(t)
	env := map[string]string{"PATH": dir + string(os.PathListSeparator) + os.Getenv("PATH")}
	result := runGmn(t, t.TempDir(), env, "--no-keyring", "--dry-run", "-o", "json",
		"feedback", "bug", "--title", "t", "--submit")
	if result.err != nil {
		t.Fatalf("feedback --dry-run failed: %v\n%s", result.err, result.stderr)
	}
	if _, err := os.Stat(logPath); err == nil {
		t.Error("--dry-run なのに gh を呼んだ")
	}
	if parseFeedback(t, result.stdout).Submitted {
		t.Error("--dry-run なのに submitted")
	}
}

func TestGmnFeedbackのsubmitはghが無ければURLを示して失敗する(t *testing.T) {
	env := map[string]string{"PATH": t.TempDir()}
	result := runGmn(t, t.TempDir(), env, "--no-keyring", "feedback", "bug", "--title", "t", "--submit")
	if result.err == nil || exitCodeOf(result.err) != 1 {
		t.Fatalf("gh が無いなら終了コード 1 のはず: err = %v\n%s", result.err, result.stderr)
	}
	if !strings.Contains(result.stderr, "https://github.com/yasuguin/gmn-cli/issues/new?") {
		t.Errorf("代わりに開く URL が無い:\n%s", result.stderr)
	}
}

func TestGmnFeedbackはtitleか種類が無ければ終了コード2(t *testing.T) {
	for _, args := range [][]string{{"feedback", "bug"}, {"feedback"}, {"feedback", "nope", "--title", "t"}} {
		result := runGmn(t, t.TempDir(), nil, append([]string{"--no-keyring"}, args...)...)
		if result.err == nil || exitCodeOf(result.err) != 2 {
			t.Errorf("%v: err = %v\n%s", args, result.err, result.stderr)
		}
	}
}

func TestGmnFeedbackのusageが出る(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "--no-keyring", "feedback", "--usage")
	if result.err != nil || !strings.Contains(result.stdout, "--submit") {
		t.Errorf("feedback --usage: err = %v\n%s%s", result.err, result.stdout, result.stderr)
	}
}

func TestGmnFeedbackのprはforkへのPRの出し方を示す(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "--no-keyring", "feedback", "pr")
	if result.err != nil {
		t.Fatalf("feedback pr failed: %v\n%s", result.err, result.stderr)
	}
	for _, want := range []string{"gh repo fork yasuguin/gmn-cli", "gmn/", "gh pr create --repo yasuguin/gmn-cli", "CONTRIBUTING"} {
		if !strings.Contains(result.stdout, want) {
			t.Errorf("%q が無い:\n%s", want, result.stdout)
		}
	}
}

func TestGmnRootのhelpにfeedbackの案内が出る(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "--no-keyring", "--help")
	if !strings.Contains(result.stdout, "gmn feedback") {
		t.Errorf("root の help に gmn feedback が無い:\n%s", result.stdout)
	}
}

// 伏せる値の一方がもう一方の一部のとき、短い方を先に置き換えると長い方の残りが本文に残る。長い方から伏せる。
func TestGmnFeedbackは一部が重なる秘密を長い方から伏せる(t *testing.T) {
	home := t.TempDir()
	writeGmnConfig(t, home, "globals:\n  user_project: corp-proj-billing-777\n")
	env := map[string]string{
		"GEMINI_ACCESS_TOKEN": "opaque-token-12345",
		"GMN_PROJECT":         "corp-proj",
	}
	body := "key opaque-token-12345-tail-xyz billing corp-proj-billing-777"
	for i := 0; i < 5; i++ { // project の置き換えは map の順なので、何度か回して偶然の成功を避ける
		result := runGmn(t, home, env, "--no-keyring", "-o", "json", "--api-key", "opaque-token-12345-tail-xyz",
			"feedback", "bug", "--title", "overlap", "--body", body)
		if result.err != nil {
			t.Fatalf("feedback failed: %v\n%s", result.err, result.stderr)
		}
		for _, bad := range []string{"tail-xyz", "billing-777"} {
			if strings.Contains(result.stdout, bad) {
				t.Fatalf("出力に %q が残っている:\n%s", bad, result.stdout)
			}
		}
	}
}

// 使われた project だけでなく、上書きされて使われなかった project の設定（共有の環境変数・設定ファイル）も伏せる。
// 接続先の不具合の報告では、環境変数の値をそのまま本文に貼ることが多い。
func TestGmnFeedbackは使われなかったprojectの設定も伏せる(t *testing.T) {
	home := t.TempDir()
	writeGmnConfig(t, home, "project: corp-config-proj\n")
	env := map[string]string{
		"GMN_PROJECT":          "gmn-env-proj",
		"GOOGLE_CLOUD_PROJECT": "corp-shared-proj",
	}
	body := "GOOGLE_CLOUD_PROJECT=corp-shared-proj and config project corp-config-proj"
	result := runGmn(t, home, env, "--no-keyring", "-o", "json", "feedback", "bug", "--title", "t", "--body", body)
	if result.err != nil {
		t.Fatalf("feedback failed: %v\n%s", result.err, result.stderr)
	}
	for _, bad := range []string{"corp-shared-proj", "corp-config-proj"} {
		if strings.Contains(result.stdout, bad) {
			t.Errorf("出力に %q が残っている:\n%s", bad, result.stdout)
		}
	}
}
