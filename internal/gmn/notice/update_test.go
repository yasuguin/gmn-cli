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
		// 端末に出す値なので、制御文字や空白を含む版は版として扱わない（端末の表示を書き換えさせない）
		{"9.9.9-\x1b[2Jfake", "0.2.0", false},
		{"9.9.9-rc 1", "0.2.0", false},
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
		{"/home/a/proj/node_modules/.pnpm/@yasuguin+gmn-cli-linux-x64@0.2.0/node_modules/@yasuguin/gmn-cli-linux-x64/bin/gmn", "linux", "pnpm update @yasuguin/gmn-cli --latest   (in your project)"},
		{"/home/a/proj/node_modules/@yasuguin/gmn-cli-linux-x64/bin/gmn", "linux", "npm install @yasuguin/gmn-cli@latest   (in your project)"},
		{`C:\Users\a\AppData\Roaming\npm\node_modules\@yasuguin\gmn-cli\node_modules\@yasuguin\gmn-cli-win32-x64\bin\gmn.exe`, "windows", "npm install -g @yasuguin/gmn-cli@latest"},
		{"/Users/a/.bun/install/global/node_modules/@yasuguin/gmn-cli-darwin-arm64/bin/gmn", "darwin", "bun add -g @yasuguin/gmn-cli@latest"},
		{`C:\Users\a\AppData\Local\pnpm-cache\dlx\abc\node_modules\@yasuguin\gmn-cli-win32-x64\bin\gmn.exe`, "windows", "pnpm dlx @yasuguin/gmn-cli@latest"},
		{`C:\Users\a\AppData\Local\uv\cache\archive-v0\abc\Lib\site-packages\gmn_cli\_bin\gmn.exe`, "windows", "uvx gmn-cli@latest"},
		{"/Users/a/.local/pipx/venvs/gmn-cli/lib/python3.12/site-packages/gmn_cli/_bin/gmn", "darwin", "pipx upgrade gmn-cli"},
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

// blockingServer は、テストが終わるまで応答しない偽の API と、呼ばれた回数を返す。
func blockingServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	release := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(func() { close(release); s.Close() })
	return s, &hits
}

func TestUpdate途中で終わった問い合わせは1時間後にやり直す(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	// 片付けは後に登録したものから走る。偽の API が応答を返した後で、問い合わせが状態を書き終えるのを待つ。
	var checks []*UpdateCheck
	t.Cleanup(func() {
		for _, u := range checks {
			u.Wait(2 * time.Second)
		}
	})
	api, hits := blockingServer(t)
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	start := func(at time.Time) { checks = append(checks, StartUpdateCheck(path, "0.2.0", at, api.URL)) }

	// 結果を待たずにプロセスが終わった実行（-o json・エラー・What's new を出した実行など）
	start(now)
	waitHits(t, hits, 1)
	// 1 時間以内は問い合わせを繰り返さない
	start(now.Add(30 * time.Minute))
	time.Sleep(100 * time.Millisecond)
	if hits.Load() != 1 {
		t.Fatalf("1 時間以内に %d 回問い合わせた", hits.Load())
	}
	// 1 日待たずに、1 時間たてばやり直す（その日の問い合わせを失わない）
	start(now.Add(2 * time.Hour))
	waitHits(t, hits, 2)
}

func TestUpdate記録の時刻が未来でも問い合わせる(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	api, hits := releaseServer(t, "gmn-v0.3.0", 200)
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	// 時計が 1 年進んでいたときの記録
	future := now.AddDate(1, 0, 0)
	update(path, func(s *State) { s.CheckedAt, s.AttemptedAt, s.NotifiedAt, s.Latest = future, future, future, "0.3.0" })
	if got := runUpdate(t, path, api.URL, now, "0.2.0"); got == "" {
		t.Error("記録が未来のせいで知らせなかった")
	}
	if hits.Load() != 1 {
		t.Errorf("記録が未来のせいで問い合わせなかった: %d", hits.Load())
	}
}

func waitHits(t *testing.T, hits *atomic.Int32, want int32) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for hits.Load() < want && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if hits.Load() != want {
		t.Fatalf("問い合わせの回数 = %d, want %d", hits.Load(), want)
	}
}

func TestUpdate問い合わせが遅くてもコマンドを待たせない(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	var u *UpdateCheck
	t.Cleanup(func() { u.Wait(2 * time.Second) })
	slow, _ := blockingServer(t)
	start := time.Now()
	u = StartUpdateCheck(path, "0.2.0", time.Now(), slow.URL)
	u.Wait(DefaultWait)
	if took := time.Since(start); took > DefaultWait+500*time.Millisecond {
		t.Errorf("%v 待たせた", took)
	}
}
