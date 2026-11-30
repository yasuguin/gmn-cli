// Package notice は、端末で人が gmn を使うときだけ stderr に出すお知らせ（更新後の What's new と更新通知）を扱う。
//
// エージェント・CI・パイプ・機械向けの出力では一切出さない。stdout には書かない。
// 状態（前回見た版）は設定と同じディレクトリの state.json に置き、読み書きに失敗しても黙って諦める。
// GMN_NO_UPDATE_NOTIFIER を設定すると止まる。
package notice

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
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
	CheckedAt       time.Time `json:"update_checked_at,omitzero"`   // 最後に問い合わせが終わった時刻（成否を問わない）
	AttemptedAt     time.Time `json:"update_attempted_at,omitzero"` // 最後に問い合わせを始めた時刻
	Latest          string    `json:"latest_version,omitempty"`     // 最後に分かった最新版
	NotifiedAt      time.Time `json:"update_notified_at,omitzero"`  // 最後に更新を知らせた時刻
	SkillNotifiedAt time.Time `json:"skill_notified_at,omitzero"`   // 最後に agent skill の更新を知らせた時刻
}

// stateMu は同じプロセスの中での state.json の読み書きを順番にする（更新の問い合わせは別の goroutine で書く）。
var stateMu sync.Mutex

// update は state.json を読み、f で変えて、変わったときだけ書き戻す。
func update(path string, f func(*State)) State {
	stateMu.Lock()
	defer stateMu.Unlock()
	s := load(path)
	before, _ := json.Marshal(s)
	f(&s)
	if after, _ := json.Marshal(s); !bytes.Equal(before, after) {
		save(path, s)
	}
	return s
}

// since は now から t までの経過時間。t が未来（時計の巻き戻し・別のマシンからの複写）なら十分に長い時間を返し、
// 問い合わせや通知が止まったままにならないようにする。
func since(now, t time.Time) time.Duration {
	if t.After(now) {
		return time.Duration(math.MaxInt64)
	}
	return now.Sub(t)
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
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return
	}
	// 一時ファイルに書いてから置き換える。同時に動く別の gmn が、書きかけの空のファイルを読まないようにする。
	tmp, err := os.CreateTemp(dir, ".state-*.json")
	if err != nil {
		return
	}
	_, werr := tmp.Write(append(data, '\n'))
	cerr := tmp.Close()
	if werr != nil || cerr != nil || os.Rename(tmp.Name(), path) != nil {
		_ = os.Remove(tmp.Name())
	}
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
