// Package notice は、端末で人が gmn を使うときだけ stderr に出すお知らせ（更新後の What's new と更新通知）を扱う。
//
// エージェント・CI・パイプ・機械向けの出力では一切出さない。stdout には書かない。
// 状態（前回見た版）は設定と同じディレクトリの state.json に置き、読み書きに失敗しても黙って諦める。
// GMN_NO_UPDATE_NOTIFIER を設定すると止まる。
package notice

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// DisableEnv を設定すると、更新に関するお知らせを出さない。
const DisableEnv = "GMN_NO_UPDATE_NOTIFIER"

const releasesURL = "https://github.com/yasuguin/gmn-cli/releases"

// Allowed は、お知らせを出してよい実行かを返す（コマンドを走らせる前に分かる条件だけ）。
// stderr が端末で、CI でも開発版でもなく、止める環境変数も無いときだけ真。
func Allowed(getenv func(string) string, stderrIsTTY bool, version string) bool {
	if !stderrIsTTY || getenv("CI") != "" || getenv(DisableEnv) != "" {
		return false
	}
	// エージェントは擬似端末で動かすことがあるので、端末でもエージェントの中なら出さない。
	for _, name := range agentEnvs {
		if getenv(name) != "" {
			return false
		}
	}
	return !strings.HasSuffix(version, "-dev")
}

// agentEnvs はコーディングエージェントが子プロセスに渡す環境変数。
var agentEnvs = []string{
	"CLAUDECODE", "CLAUDE_CODE", "CURSOR_AGENT", "CODEX", "CODEX_SANDBOX", "AIDER", "CLINE",
	"WINDSURF_AGENT", "GITHUB_COPILOT", "AMAZON_Q", "GEMINI_CLI", "GEMINI_CODE_ASSIST", "SRC_CODY",
	"FORCE_AGENT_MODE",
}

// State は state.json の中身。
type State struct {
	LastSeenVersion string    `json:"last_seen_version,omitempty"`
	CheckedAt       time.Time `json:"update_checked_at,omitzero"`  // 最後に最新版を問い合わせた時刻
	Latest          string    `json:"latest_version,omitempty"`    // 最後に分かった最新版
	NotifiedAt      time.Time `json:"update_notified_at,omitzero"` // 最後に更新を知らせた時刻
}

// stateMu は同じプロセスの中での state.json の読み書きを順番にする（更新の問い合わせは別の goroutine で書く）。
var stateMu sync.Mutex

// update は state.json を読み、f で変えて書き戻す。
func update(path string, f func(*State)) State {
	stateMu.Lock()
	defer stateMu.Unlock()
	s := load(path)
	f(&s)
	save(path, s)
	return s
}

// StatePath は設定ファイルと同じディレクトリの state.json。
func StatePath(configPath string) string {
	if configPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(configPath), "state.json")
}

func load(path string) State {
	var s State
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &s)
	}
	return s
}

func save(path string, s State) {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	_ = os.WriteFile(path, append(data, '\n'), 0o600)
}

// ReleaseURL は版のリリースノートの URL。
func ReleaseURL(version string) string {
	return releasesURL + "/tag/gmn-v" + version
}

// WhatsNew は、版が上がってから最初の実行で 1 回だけ、変更点の URL を出す。
// 初めて入れたときは出さずに版だけ覚える。出したら真を返す。
func WhatsNew(w io.Writer, path, current string) bool {
	if path == "" {
		return false
	}
	stateMu.Lock()
	defer stateMu.Unlock()
	s := load(path)
	if s.LastSeenVersion == current {
		return false
	}
	shown := s.LastSeenVersion != ""
	if shown {
		// 版を下げた場合もあるので「更新した」とは言わず、前の版と並べる。
		fmt.Fprintf(w, "gmn %s is installed (was %s). What's new: %s\n", current, s.LastSeenVersion, ReleaseURL(current))
	}
	s.LastSeenVersion = current
	save(path, s)
	return shown
}
