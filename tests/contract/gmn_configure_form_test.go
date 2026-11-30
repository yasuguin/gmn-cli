package contract_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// configure のフォームでも Agent Platform の接続先を設定できる。フラグを知らない人の入口。
// 端末につながっていないときは 1 行ずつ尋ねる形になるので、標準入力から答えを流し込む。

func runGmnWithStdin(t *testing.T, home, stdin string, args ...string) commandResult {
	t.Helper()
	cmd := exec.Command(buildGmnBinary(t), args...)
	cmd.Env = isolatedEnv(home, nil)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return commandResult{stdout: stdout.String(), stderr: stderr.String(), err: err}
}

func TestGmnConfigureのフォームでbackendとprojectを設定できる(t *testing.T) {
	home := t.TempDir()
	// fork の欄（backend・project・location）の後に、本家の欄（api-key ほか 5 つ）が続く。空行は「変えない」。
	stdin := "vertex\nform-proj\n\n" + strings.Repeat("\n", 5)
	result := runGmnWithStdin(t, home, stdin, "--no-keyring", "configure", "--interactive")
	if result.err != nil {
		t.Fatalf("configure --interactive failed: %v\nstdout:\n%s\nstderr:\n%s", result.err, result.stdout, result.stderr)
	}
	body, err := os.ReadFile(filepath.Join(home, ".config", "gmn", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"backend: vertex", "project: form-proj"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("config.yaml に %q が無い:\n%s\nstdout:\n%s", want, body, result.stdout)
		}
	}
	if strings.Contains(string(body), "location:") {
		t.Errorf("空行の location が保存された:\n%s", body)
	}
}

func TestGmnConfigureのhelpのSettingsにbackendとprojectとlocationが出る(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "configure", "--help")
	if result.err != nil {
		t.Fatalf("configure --help failed: %v\n%s", result.err, result.stderr)
	}
	settings := result.stdout[strings.Index(result.stdout, "Settings Flags:"):]
	for _, want := range []string{"--backend", "--project", "--location"} {
		if !strings.Contains(settings, want) {
			t.Errorf("Settings Flags に %s が無い:\n%s", want, settings)
		}
	}
}

func TestGmnConfigureは本家のファイルに手を入れない(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(root, "internal", "cli", "configure.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "gmn") {
		t.Errorf("internal/cli/configure.go に fork の行がある。configure の拡張は internal/gmn/configurecmd で包んで行う")
	}
}
