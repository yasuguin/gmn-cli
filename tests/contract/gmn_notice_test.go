package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gmn のお知らせ（What's new・更新通知）の契約。端末で人が使うときだけ動き、
// エージェント・CI・パイプでは何も出さず、状態も書かない。テストの実行は端末ではない。

func TestGmnお知らせは端末でない実行では何も出さず状態も書かない(t *testing.T) {
	home := t.TempDir()
	stateDir := filepath.Join(home, ".config", "gmn")
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		t.Fatal(err)
	}
	// 前の版を見たことがある状態にしておく（端末なら What's new が出る条件）
	statePath := filepath.Join(stateDir, "state.json")
	if err := os.WriteFile(statePath, []byte(`{"last_seen_version":"0.0.1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	result := runGmn(t, home, nil, "--no-keyring", "models")
	if result.err != nil {
		t.Fatalf("models failed: %v\n%s", result.err, result.stderr)
	}
	for _, bad := range []string{"What's new", "is installed (was", "new version"} {
		if strings.Contains(result.stderr+result.stdout, bad) {
			t.Errorf("端末でないのにお知らせ %q を出した:\n%s", bad, result.stderr)
		}
	}
	data, _ := os.ReadFile(statePath)
	if string(data) != `{"last_seen_version":"0.0.1"}` {
		t.Errorf("端末でないのに状態を書き換えた: %s", data)
	}
}

