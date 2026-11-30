package contract_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/google-gemini/gemini-api-cli/internal/gmn/notice"
)

// skillDigest は gmn-skill-revision の行を除いた SKILL.md の sha256 の先頭 12 文字。
// SKILL.md を変えたらこのテストが落ちる。notice.SkillRevision と SKILL.md の gmn-skill-revision を
// 1 つ上げ、ここを新しい値に直す（入れたままの古い skill に更新を案内するため）。
const skillDigest = "d589509db830"

var skillRevisionLine = regexp.MustCompile(`(?m)^\s*gmn-skill-revision:\s*"?(\d+)"?\s*\n`)

func TestGmnSkillの版は本体の版と同じ(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(root, "skills", "gmn-cli", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	m := skillRevisionLine.FindSubmatch(body)
	if m == nil {
		t.Fatal("SKILL.md の metadata に gmn-skill-revision が無い")
	}
	if got, _ := strconv.Atoi(string(m[1])); got != notice.SkillRevision {
		t.Errorf("SKILL.md の gmn-skill-revision = %d、notice.SkillRevision = %d。同じにする", got, notice.SkillRevision)
	}
	sum := sha256.Sum256([]byte(skillRevisionLine.ReplaceAllString(string(body), "")))
	if got := hex.EncodeToString(sum[:])[:12]; got != skillDigest {
		t.Errorf("SKILL.md が変わった（digest %s）。notice.SkillRevision と SKILL.md の gmn-skill-revision を 1 つ上げ、skillDigest を %q にする", got, got)
	}
}

func TestGmnは古いagent_skillに更新のコマンドを示す(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".agents", "skills", "gmn-cli")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("---\nname: gmn-cli\ndescription: old\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result := runGmn(t, home, nil, "--no-keyring", "version")
	if result.err != nil {
		t.Fatalf("version failed: %v\n%s", result.err, result.stderr)
	}
	if !strings.Contains(result.stderr, "npx skills update gmn-cli -g") || strings.Contains(result.stdout, "npx skills") {
		t.Errorf("stderr に更新のコマンドが無い、または stdout に出た:\nstdout:\n%s\nstderr:\n%s", result.stdout, result.stderr)
	}
}
