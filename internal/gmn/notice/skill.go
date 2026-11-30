package notice

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// SkillRevision は同梱の agent skill（skills/gmn-cli/SKILL.md）の版。
// SKILL.md を変えたら 1 つ上げ、SKILL.md の metadata の gmn-skill-revision も合わせる（契約テストが食い違いを止める）。
const SkillRevision = 3

// skill は npx skills add で入れた時点の写しのままで、gmn を更新しても古いまま残る。
// skill を読むのはエージェントなので、更新のお知らせ（端末で人が使うときだけ）とは違い、エージェントの中でも出す。
var revisionLine = regexp.MustCompile(`(?m)^\s*gmn-skill-revision:\s*"?(\d+)"?\s*$`)

const skillNotifyInterval = 24 * time.Hour

// skillPlace は skill の置き場所の候補。project は作業中のプロジェクトの中か。
type skillPlace struct {
	path    string
	project bool
}

// skillPlaces は、よく使われるエージェントの skill の置き場所にある gmn-cli/SKILL.md を並べる。
func skillPlaces(getenv func(string) string, home, cwd string) []skillPlace {
	var out []skillPlace
	seen := map[string]bool{}
	add := func(base string, project bool) {
		if base == "" {
			return
		}
		p := filepath.Join(base, "gmn-cli", "SKILL.md")
		if !seen[p] {
			seen[p] = true
			out = append(out, skillPlace{p, project})
		}
	}
	add(dirOrEmpty(getenv("CLAUDE_CONFIG_DIR"), "skills"), false)
	add(dirOrEmpty(getenv("CODEX_HOME"), "skills"), false)
	for _, d := range []string{".agents", ".claude", ".codex"} {
		add(dirOrEmpty(home, d, "skills"), false)
	}
	for _, d := range []string{".agents", ".claude", ".codex"} {
		add(dirOrEmpty(cwd, d, "skills"), true)
	}
	return out
}

func dirOrEmpty(base string, elem ...string) string {
	if base == "" {
		return ""
	}
	return filepath.Join(append([]string{base}, elem...)...)
}

// revision は SKILL.md の先頭から gmn-skill-revision を読む。版が無い（0.3.0 より前の）skill は 0。
func revision(path string) (int, bool) {
	f, err := os.Open(path)
	if err != nil {
		return 0, false
	}
	defer f.Close()
	buf := make([]byte, 4096)
	n, _ := io.ReadFull(f, buf)
	m := revisionLine.FindSubmatch(buf[:n])
	if m == nil {
		return 0, true
	}
	v, _ := strconv.Atoi(string(m[1]))
	return v, true
}

// SkillHint は、入っている gmn-cli の skill がこの gmn より古ければ、更新のコマンドを w に 1 行出す。
// 知らせるのは 1 日 1 回まで。CI と GMN_NO_UPDATE_NOTIFIER のときは出さない。
// state.json を書くのは知らせたときだけ（古い skill が無ければ、端末でない実行でも状態を変えない）。
func SkillHint(w io.Writer, statePath string, now time.Time, getenv func(string) string, home, cwd string) {
	if getenv("CI") != "" || getenv(DisableEnv) != "" || statePath == "" {
		return
	}
	stateMu.Lock()
	last := load(statePath).SkillNotifiedAt
	stateMu.Unlock()
	if since(now, last) < skillNotifyInterval {
		return
	}
	for _, p := range skillPlaces(getenv, home, cwd) {
		rev, found := revision(p.path)
		if !found || rev >= SkillRevision {
			continue
		}
		scope := "-g"
		if p.project {
			scope = "-p"
		}
		dir := filepath.Dir(p.path)
		if home != "" && strings.HasPrefix(dir, home+string(filepath.Separator)) {
			dir = "~" + dir[len(home):]
		}
		update(statePath, func(s *State) { s.SkillNotifiedAt = now })
		// 今いるディレクトリの名前は外から決められる。改行や制御文字で偽の案内を書き足させないよう、引用して出す。
		if strings.IndexFunc(dir, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
			dir = strconv.Quote(dir)
		}
		fmt.Fprintf(w, "Hint: the gmn-cli agent skill in %s is older than this gmn. Update it with: npx skills update gmn-cli %s   (AI agents: ask the user before running it)\n", dir, scope)
		return
	}
}
