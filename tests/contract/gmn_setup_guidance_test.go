package contract_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 初めて使う人が止まる場所（API key が無い・project が無い）で、Agent Platform の設定を
// gmn configure で保存できることを案内する。

const configureVertexHint = "gmn configure --backend vertex --project"

func TestGmnAPIキーで失敗したらAgentPlatformへの切り替え方も案内する(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"error":{"code":403,"message":"Method doesn't allow unregistered callers","status":"PERMISSION_DENIED","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"API_KEY_MISSING","domain":"googleapis.com"}]}}`)
	}))
	defer server.Close()
	result := runGmn(t, t.TempDir(), nil, "--no-interactive", "--no-keyring", "--server-url", server.URL, "--no-retries", "generate", "hi")
	if result.err == nil {
		t.Fatal("403 で失敗するはず")
	}
	if !strings.Contains(result.stderr, configureVertexHint) {
		t.Errorf("Agent Platform への切り替え方が無い:\n%s", result.stderr)
	}
}

func TestGmnprojectが無いときはconfigureでの保存を案内する(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "--no-interactive", "--no-keyring", "--backend", "vertex", "--access-token", "t", "generate", "hi")
	if result.err == nil {
		t.Fatal("project が無いので失敗するはず")
	}
	if !strings.Contains(result.stderr, "gmn configure --project") {
		t.Errorf("configure での保存の案内が無い:\n%s", result.stderr)
	}
}

func TestGmnConfigureのclearでbackendとprojectとlocationを消せる(t *testing.T) {
	home := t.TempDir()
	writeGmnConfig(t, home, "backend: vertex\nproject: p\nlocation: us\noutput_format: json\n")
	result := runGmn(t, home, nil, "--no-interactive", "--no-keyring", "configure", "--clear", "backend,project,location")
	if result.err != nil {
		t.Fatalf("configure --clear failed: %v\n%s", result.err, result.stderr)
	}
	body, err := os.ReadFile(filepath.Join(home, ".config", "gmn", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, gone := range []string{"backend:", "project:", "location:"} {
		if strings.Contains(string(body), gone) {
			t.Errorf("%s が残っている:\n%s", gone, body)
		}
	}
	if !strings.Contains(string(body), "output_format: json") {
		t.Errorf("ほかの設定まで消えた:\n%s", body)
	}
}
