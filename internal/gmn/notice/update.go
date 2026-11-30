package notice

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// GitHubAPI は最新版を問い合わせる先。
const GitHubAPI = "https://api.github.com"

// DefaultWait は、コマンドが終わった後に問い合わせの完了を待つ上限。待つのは問い合わせが走っている
// 実行（1 日 1 回）だけで、API を呼ぶコマンドはふつうその間に終わっている。これより遅ければ今回は諦める。
const DefaultWait = time.Second

const (
	checkInterval  = 24 * time.Hour // 問い合わせは 1 日 1 回まで
	retryInterval  = time.Hour      // 結果を待たずに終わった問い合わせは、1 時間たてばやり直す
	notifyInterval = 24 * time.Hour // 知らせるのも 1 日 1 回まで
	requestTimeout = 3 * time.Second
)

// UpdateCheck は 1 回の実行の中で走る更新の問い合わせ。
type UpdateCheck struct {
	path, current string
	done          chan struct{}
}

// StartUpdateCheck は、前回の問い合わせから 1 日たっていれば、別の goroutine で GitHub Releases に
// 最新版を問い合わせ、結果を state.json に覚える。コマンドの実行と並行して走る。
func StartUpdateCheck(path, current string, now time.Time, api string) *UpdateCheck {
	u := &UpdateCheck{path: path, current: current, done: make(chan struct{})}
	if path == "" {
		close(u.done)
		return u
	}
	// 始めた時刻を先に書く。結果を待たずにプロセスが終わっても（-o json・エラー・What's new を出した実行）、
	// 問い合わせを毎回繰り返さず、1 時間後にやり直してその日の結果を失わない。
	due := false
	update(path, func(s *State) {
		if since(now, s.CheckedAt) >= checkInterval && since(now, s.AttemptedAt) >= retryInterval {
			due, s.AttemptedAt = true, now
		}
	})
	if !due {
		close(u.done)
		return u
	}
	go func() {
		defer close(u.done)
		latest, err := fetchLatest(api, current)
		update(path, func(s *State) {
			// 失敗しても終わった時刻は進め、同じ日に問い合わせを繰り返さない。
			s.CheckedAt = now
			if err == nil {
				s.Latest = latest
			}
		})
	}()
	return u
}

// Wait は問い合わせの完了を最大 d だけ待つ。
func (u *UpdateCheck) Wait(d time.Duration) {
	select {
	case <-u.done:
	case <-time.After(d):
	}
}

// Notify は、覚えている最新版が今の版より新しく、前に知らせてから 1 日たっていれば、
// 入れた方法に合う更新コマンドと変更点の URL を出す。
func (u *UpdateCheck) Notify(w io.Writer, exe, goos string, now time.Time) {
	if u.path == "" {
		return
	}
	var latest string
	update(u.path, func(s *State) {
		if !newer(s.Latest, u.current) || since(now, s.NotifiedAt) < notifyInterval {
			return
		}
		latest, s.NotifiedAt = s.Latest, now
	})
	if latest == "" {
		return
	}
	fmt.Fprintf(w, "A new version of gmn is available: %s -> %s\n", u.current, latest)
	fmt.Fprintf(w, "Upgrade: %s\n", UpgradeHint(exe, goos))
	fmt.Fprintf(w, "What's new: %s   (turn off: %s=1)\n", ReleaseURL(latest), DisableEnv)
}

func fetchLatest(api, current string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"/repos/yasuguin/gmn-cli/releases/latest", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "gmn/"+current)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("releases/latest: %s", resp.Status)
	}
	var body struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return "", err
	}
	return strings.TrimPrefix(body.TagName, "gmn-v"), nil
}

// newer は latest が current より新しいかを返す。形が読めなければ偽（誤って知らせない）。
// プレリリース（-rc.1 など）は同じ番号の正式版より古い。
func newer(latest, current string) bool {
	l, lok := parseVersion(latest)
	c, cok := parseVersion(current)
	if !lok || !cok {
		return false
	}
	for i := 0; i < 3; i++ {
		if l.nums[i] != c.nums[i] {
			return l.nums[i] > c.nums[i]
		}
	}
	return l.pre == "" && c.pre != ""
}

type version struct {
	nums [3]int
	pre  string
}

func parseVersion(v string) (version, bool) {
	core, pre, _ := strings.Cut(v, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return version{}, false
	}
	var out version
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return version{}, false
		}
		out.nums[i] = n
	}
	// 版は端末にそのまま出すので、pre-release の部分は semver の文字だけに限る（制御文字で表示を書き換えさせない）。
	if pre != "" && !preRelease.MatchString(pre) {
		return version{}, false
	}
	out.pre = pre
	return out, true
}

var preRelease = regexp.MustCompile(`^[0-9A-Za-z.-]+$`)

// UpgradeHint は、実行ファイルの場所から入れた方法を推し量り、それに合う更新コマンドを返す。
// 分からなければ install.sh（Windows はダウンロードのページ）を示す。
func UpgradeHint(exe, goos string) string {
	p := strings.ReplaceAll(exe, `\`, "/")
	switch {
	case strings.Contains(p, "/Caskroom/gmn-cli/"):
		return "brew upgrade --cask gmn-cli"
	case strings.Contains(p, "/mise/installs/github-yasuguin-gmn-cli/"):
		return "mise upgrade github:yasuguin/gmn-cli"
	case strings.Contains(p, "/mise/installs/npm-yasuguin-gmn-cli/"):
		return "mise upgrade npm:@yasuguin/gmn-cli"
	case strings.Contains(p, "/_npx/"):
		return "npx @yasuguin/gmn-cli@latest"
	case strings.Contains(p, "/pnpm/dlx/") || strings.Contains(p, "/pnpm-cache/dlx/"):
		return "pnpm dlx @yasuguin/gmn-cli@latest"
	case strings.Contains(p, "/pnpm/global/"):
		return "pnpm add -g @yasuguin/gmn-cli@latest"
	case strings.Contains(p, "/.bun/install/global/"):
		return "bun add -g @yasuguin/gmn-cli@latest"
	case strings.Contains(p, "/lib/node_modules/") || strings.Contains(p, "/npm/node_modules/"):
		return "npm install -g @yasuguin/gmn-cli@latest"
	// ここまでに当たらない node_modules はプロジェクトの依存。global に入れさせず、プロジェクトの中で上げる。
	case strings.Contains(p, "/node_modules/.pnpm/"):
		return "pnpm update @yasuguin/gmn-cli --latest   (in your project)"
	case strings.Contains(p, "/node_modules/"):
		return "npm install @yasuguin/gmn-cli@latest   (in your project)"
	case strings.Contains(p, "/uv/tools/"):
		return "uv tool upgrade gmn-cli"
	case strings.Contains(p, "/uv/archive-") || strings.Contains(p, "/uv/cache/archive-"):
		return "uvx gmn-cli@latest"
	case strings.Contains(p, "/pipx/venvs/"):
		return "pipx upgrade gmn-cli"
	case strings.Contains(p, "/site-packages/"):
		return "pip install -U gmn-cli"
	case goos == "windows":
		return "https://github.com/yasuguin/gmn-cli/releases/latest"
	}
	return "curl -fsSL https://raw.githubusercontent.com/yasuguin/gmn-cli/main/scripts/gmn/install.sh | bash"
}
