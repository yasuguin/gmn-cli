package contract_test

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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

// fakeGh は引数と stdin を記録し、起票した issue の URL を返す偽の gh を置いたディレクトリを返す。
func fakeGh(t *testing.T) (dir, logPath string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("偽の gh は sh で書いている")
	}
	dir = t.TempDir()
	logPath = filepath.Join(dir, "gh.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" >" + logPath + "\ncat >>" + logPath + "\necho https://github.com/yasuguin/gmn-cli/issues/999\n"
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

func TestGmnFeedbackはtitleが無ければ終了コード2(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "--no-keyring", "feedback", "bug")
	if result.err == nil || exitCodeOf(result.err) != 2 {
		t.Fatalf("err = %v\n%s", result.err, result.stderr)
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
