package notice

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewerは版を正しく比べる(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"0.3.0", "0.2.0", true},
		{"0.10.0", "0.9.0", true},
		{"1.0.0", "0.99.99", true},
		{"0.2.0", "0.2.0", false},
		{"0.2.0", "0.3.0", false},
		{"0.2.0", "0.2.0-rc.1", true},
		{"0.2.0-rc.2", "0.2.0", false},
		{"", "0.2.0", false},
		{"garbage", "0.2.0", false},
	}
	for _, c := range cases {
		if got := newer(c.latest, c.current); got != c.want {
			t.Errorf("newer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestUpgradeHintは入れた方法に合う更新コマンドを返す(t *testing.T) {
	cases := []struct{ exe, goos, want string }{
		{"/opt/homebrew/Caskroom/gmn-cli/0.2.0/gmn", "darwin", "brew upgrade --cask gmn-cli"},
		{"/Users/a/.local/share/mise/installs/github-yasuguin-gmn-cli/0.2.0/gmn", "darwin", "mise upgrade github:yasuguin/gmn-cli"},
		{"/Users/a/.local/share/mise/installs/npm-yasuguin-gmn-cli/0.2.0/lib/node_modules/@yasuguin/gmn-cli-darwin-arm64/bin/gmn", "darwin", "mise upgrade npm:@yasuguin/gmn-cli"},
		{"/Users/a/.npm/_npx/abc/node_modules/@yasuguin/gmn-cli-darwin-arm64/bin/gmn", "darwin", "npx @yasuguin/gmn-cli@latest"},
		{"/Users/a/Library/Caches/pnpm/dlx/abc/node_modules/@yasuguin/gmn-cli-darwin-arm64/bin/gmn", "darwin", "pnpm dlx @yasuguin/gmn-cli@latest"},
		{"/Users/a/Library/pnpm/global/5/.pnpm/@yasuguin+gmn-cli-darwin-arm64@0.2.0/node_modules/@yasuguin/gmn-cli-darwin-arm64/bin/gmn", "darwin", "pnpm add -g @yasuguin/gmn-cli@latest"},
		{"/usr/local/lib/node_modules/@yasuguin/gmn-cli/node_modules/@yasuguin/gmn-cli-darwin-x64/bin/gmn", "darwin", "npm install -g @yasuguin/gmn-cli@latest"},
		{"/Users/a/.local/share/uv/tools/gmn-cli/lib/python3.12/site-packages/gmn_cli/_bin/gmn", "darwin", "uv tool upgrade gmn-cli"},
		{"/Users/a/.cache/uv/archive-v0/abc/lib/python3.12/site-packages/gmn_cli/_bin/gmn", "linux", "uvx gmn-cli@latest"},
		{"/home/a/venv/lib/python3.12/site-packages/gmn_cli/_bin/gmn", "linux", "pip install -U gmn-cli"},
		{"/usr/local/bin/gmn", "linux", "curl -fsSL https://raw.githubusercontent.com/yasuguin/gmn-cli/main/scripts/gmn/install.sh | bash"},
		{`C:\Users\a\bin\gmn.exe`, "windows", "https://github.com/yasuguin/gmn-cli/releases/latest"},
	}
	for _, c := range cases {
		if got := UpgradeHint(c.exe, c.goos); got != c.want {
			t.Errorf("UpgradeHint(%q) = %q, want %q", c.exe, got, c.want)
		}
	}
}

// releaseServer は最新版を返す偽の GitHub API と、呼ばれた回数を返す。
func releaseServer(t *testing.T, tag string, status int) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/repos/yasuguin/gmn-cli/releases/latest" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(status)
		fmt.Fprintf(w, `{"tag_name":%q}`, tag)
	}))
	t.Cleanup(s.Close)
	return s, &hits
}

func runUpdate(t *testing.T, path, api string, now time.Time, current string) string {
	t.Helper()
	var out bytes.Buffer
	u := StartUpdateCheck(path, current, now, api)
	u.Wait(2 * time.Second) // テストでは問い合わせの完了を待つ
	u.Notify(&out, "/usr/local/bin/gmn", "linux", now)
	return out.String()
}

func TestUpdate新しい版があれば1日1回だけ知らせる(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	api, hits := releaseServer(t, "gmn-v0.3.0", 200)
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

	got := runUpdate(t, path, api.URL, now, "0.2.0")
	for _, want := range []string{"0.2.0", "0.3.0", "install.sh | bash", ReleaseURL("0.3.0"), DisableEnv} {
		if !strings.Contains(got, want) {
			t.Errorf("通知に %q が無い:\n%s", want, got)
		}
	}
	// 同じ日のうちは問い合わせも通知もしない
	if got := runUpdate(t, path, api.URL, now.Add(3*time.Hour), "0.2.0"); got != "" {
		t.Errorf("同じ日に 2 回知らせた:\n%s", got)
	}
	if hits.Load() != 1 {
		t.Errorf("同じ日に %d 回問い合わせた", hits.Load())
	}
	// 翌日はまた知らせる
	if got := runUpdate(t, path, api.URL, now.Add(25*time.Hour), "0.2.0"); got == "" {
		t.Error("翌日に知らせなかった")
	}
}

func TestUpdate最新なら何も出さない(t *testing.T) {
	api, _ := releaseServer(t, "gmn-v0.3.0", 200)
	if got := runUpdate(t, filepath.Join(t.TempDir(), "state.json"), api.URL, time.Now(), "0.3.0"); got != "" {
		t.Errorf("最新なのに知らせた:\n%s", got)
	}
}

func TestUpdate問い合わせに失敗しても何も出さない(t *testing.T) {
	api, _ := releaseServer(t, "", 500)
	if got := runUpdate(t, filepath.Join(t.TempDir(), "state.json"), api.URL, time.Now(), "0.2.0"); got != "" {
		t.Errorf("失敗したのに知らせた:\n%s", got)
	}
}

func TestUpdate問い合わせが遅くてもコマンドを待たせない(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(3 * time.Second)
	}))
	t.Cleanup(slow.Close)
	start := time.Now()
	u := StartUpdateCheck(filepath.Join(t.TempDir(), "state.json"), "0.2.0", time.Now(), slow.URL)
	u.Wait(DefaultWait)
	if took := time.Since(start); took > DefaultWait+500*time.Millisecond {
		t.Errorf("%v 待たせた", took)
	}
}
