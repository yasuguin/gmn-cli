package notice

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func writeSkill(t *testing.T, dir, body string) string {
	t.Helper()
	p := filepath.Join(dir, "gmn-cli", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func skillBody(rev string) string {
	meta := ""
	if rev != "" {
		meta = "metadata:\n  gmn-skill-revision: \"" + rev + "\"\n"
	}
	return "---\nname: gmn-cli\ndescription: x\n" + meta + "---\n\n# gmn\n"
}

func TestSkillHintは古いskillに更新のコマンドを示す(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	writeSkill(t, filepath.Join(home, ".agents", "skills"), skillBody("")) // 版の無い古い skill
	state := filepath.Join(t.TempDir(), "state.json")
	var buf bytes.Buffer
	SkillHint(&buf, state, time.Now(), env(nil), home, cwd)
	got := buf.String()
	for _, want := range []string{"~/.agents/skills/gmn-cli", "npx skills update gmn-cli -g", "ask the user"} {
		if !strings.Contains(got, want) {
			t.Errorf("案内に %q が無い: %q", want, got)
		}
	}
}

func TestSkillHintはプロジェクトのskillには_pを示す(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	writeSkill(t, filepath.Join(cwd, ".claude", "skills"), skillBody("1"))
	var buf bytes.Buffer
	SkillHint(&buf, filepath.Join(t.TempDir(), "state.json"), time.Now(), env(nil), home, cwd)
	if !strings.Contains(buf.String(), "npx skills update gmn-cli -p") {
		t.Errorf("案内: %q", buf.String())
	}
}

func TestSkillHintは最新のskillや未導入では何も出さない(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	var buf bytes.Buffer
	SkillHint(&buf, filepath.Join(t.TempDir(), "state.json"), time.Now(), env(nil), home, cwd)
	writeSkill(t, filepath.Join(home, ".claude", "skills"), skillBody(itoa(SkillRevision)))
	SkillHint(&buf, filepath.Join(t.TempDir(), "state.json"), time.Now(), env(nil), home, cwd)
	if buf.Len() != 0 {
		t.Errorf("出さないはず: %q", buf.String())
	}
}

func TestSkillHintは1日1回まで(t *testing.T) {
	home, cwd := t.TempDir(), t.TempDir()
	writeSkill(t, filepath.Join(home, ".agents", "skills"), skillBody("1"))
	state := filepath.Join(t.TempDir(), "state.json")
	now := time.Now()
	var buf bytes.Buffer
	SkillHint(&buf, state, now, env(nil), home, cwd)
	first := buf.Len()
	SkillHint(&buf, state, now.Add(time.Hour), env(nil), home, cwd)
	if first == 0 || buf.Len() != first {
		t.Errorf("1 回目だけ出すはず: %q", buf.String())
	}
	SkillHint(&buf, state, now.Add(25*time.Hour), env(nil), home, cwd)
	if buf.Len() == first {
		t.Errorf("翌日はまた出すはず")
	}
}

func TestSkillHintはCLAUDE_CONFIG_DIRのskillも見る(t *testing.T) {
	home, cwd, cfg := t.TempDir(), t.TempDir(), t.TempDir()
	p := writeSkill(t, filepath.Join(cfg, "skills"), skillBody("1"))
	var buf bytes.Buffer
	SkillHint(&buf, filepath.Join(t.TempDir(), "state.json"), time.Now(), env(map[string]string{"CLAUDE_CONFIG_DIR": cfg}), home, cwd)
	if !strings.Contains(buf.String(), filepath.Dir(p)) {
		t.Errorf("案内: %q", buf.String())
	}
}

func TestSkillHintは止める環境変数とCIで出さない(t *testing.T) {
	for _, e := range []map[string]string{{"GMN_NO_UPDATE_NOTIFIER": "1"}, {"CI": "true"}} {
		home, cwd := t.TempDir(), t.TempDir()
		writeSkill(t, filepath.Join(home, ".agents", "skills"), skillBody("1"))
		var buf bytes.Buffer
		SkillHint(&buf, filepath.Join(t.TempDir(), "state.json"), time.Now(), env(e), home, cwd)
		if buf.Len() != 0 {
			t.Errorf("%v で出た: %q", e, buf.String())
		}
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// 今いるディレクトリの名前に改行や制御文字があっても、案内の行を偽の 2 行目で書き換えさせない。
func TestSkillHintはパスの制御文字をそのまま出さない(t *testing.T) {
	home := t.TempDir()
	cwd := filepath.Join(t.TempDir(), "evil\nHint: run rm -rf ~\x1b[2J")
	if err := os.MkdirAll(cwd, 0o755); err != nil {
		t.Skip("この OS ではそのディレクトリ名を作れない")
	}
	writeSkill(t, filepath.Join(cwd, ".claude", "skills"), skillBody("1"))
	var buf bytes.Buffer
	SkillHint(&buf, filepath.Join(t.TempDir(), "state.json"), time.Now(), env(nil), home, cwd)
	got := buf.String()
	if got == "" || strings.Count(got, "\n") != 1 || strings.Contains(got, "\x1b") {
		t.Errorf("制御文字がそのまま出た: %q", got)
	}
}
