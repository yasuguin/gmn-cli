package notice

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestAllowedは端末で人が使うときだけ真(t *testing.T) {
	cases := []struct {
		name    string
		tty     bool
		env     map[string]string
		version string
		want    bool
	}{
		{"端末", true, nil, "0.3.0", true},
		{"端末でない", false, nil, "0.3.0", false},
		{"CI", true, map[string]string{"CI": "true"}, "0.3.0", false},
		{"止める環境変数", true, map[string]string{"GMN_NO_UPDATE_NOTIFIER": "1"}, "0.3.0", false},
		{"開発版", true, nil, "0.1.0-dev", false},
		{"Claude Code の中", true, map[string]string{"CLAUDECODE": "1"}, "0.3.0", false},
		{"Codex の中", true, map[string]string{"CODEX_SANDBOX": "seatbelt"}, "0.3.0", false},
	}
	for _, c := range cases {
		if got := Allowed(env(c.env), c.tty, c.version); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestWhatsNewは版が上がった最初の1回だけ出す(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	var out bytes.Buffer

	// 初めて入れたときは何も出さず、版だけ覚える
	WhatsNew(&out, path, "0.2.0")
	if out.Len() != 0 {
		t.Errorf("初回に出した: %q", out.String())
	}
	// 同じ版のままなら出さない
	WhatsNew(&out, path, "0.2.0")
	if out.Len() != 0 {
		t.Errorf("同じ版で出した: %q", out.String())
	}
	// 上がったら 1 回だけ出す
	WhatsNew(&out, path, "0.3.0")
	got := out.String()
	for _, want := range []string{"0.3.0", "https://github.com/yasuguin/gmn-cli/releases/tag/gmn-v0.3.0"} {
		if !strings.Contains(got, want) {
			t.Errorf("What's new に %q が無い: %q", want, got)
		}
	}
	out.Reset()
	WhatsNew(&out, path, "0.3.0")
	if out.Len() != 0 {
		t.Errorf("2 回目も出した: %q", out.String())
	}
}

func TestWhatsNewは状態を保存できなくても失敗しない(t *testing.T) {
	var out bytes.Buffer
	WhatsNew(&out, filepath.Join(t.TempDir(), "missing", "\x00", "state.json"), "0.3.0")
}
