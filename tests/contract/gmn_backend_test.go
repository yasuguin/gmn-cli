package contract_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gmn の接続先（backend）の契約。Gemini API と Agent Platform（旧 Vertex AI）の切り替えを固定する。

// dryRunURL は generate --dry-run が示すリクエスト URL を返す。
func dryRunURL(t *testing.T, home string, env map[string]string, args ...string) string {
	t.Helper()
	full := append([]string{"--no-interactive", "--no-keyring", "--dry-run", "-o", "json"}, args...)
	full = append(full, "generate", "hi")
	result := runGmn(t, home, env, full...)
	if result.err != nil {
		t.Fatalf("generate --dry-run failed: %v\n%s", result.err, result.stderr)
	}
	var parsed struct {
		Request struct {
			URL     string              `json:"url"`
			Headers map[string][]string `json:"headers"`
		} `json:"request"`
	}
	if err := json.Unmarshal([]byte(result.stdout), &parsed); err != nil {
		t.Fatalf("dry-run の出力が JSON ではない: %v\n%s", err, result.stdout)
	}
	return parsed.Request.URL
}

func writeGmnConfig(t *testing.T, home, body string) {
	t.Helper()
	dir := filepath.Join(home, ".config", "gmn")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestGmnBackend何も設定しないとGeminiAPIに送る(t *testing.T) {
	got := dryRunURL(t, t.TempDir(), nil, "--api-key", "k")
	if got != "https://generativelanguage.googleapis.com/v1beta/interactions" {
		t.Errorf("url = %s", got)
	}
}

func TestGmnBackendVertexのglobalはaiplatformのホストに向く(t *testing.T) {
	got := dryRunURL(t, t.TempDir(), nil, "--backend", "vertex", "--project", "my-proj")
	want := "https://aiplatform.googleapis.com/v1beta1/projects/my-proj/locations/global/interactions"
	if got != want {
		t.Errorf("url = %s, want %s", got, want)
	}
}

func TestGmnBackendリージョンならホスト名にlocationが入る(t *testing.T) {
	got := dryRunURL(t, t.TempDir(), nil, "--backend", "vertex", "--project", "my-proj", "--location", "asia-northeast1")
	want := "https://asia-northeast1-aiplatform.googleapis.com/v1beta1/projects/my-proj/locations/asia-northeast1/interactions"
	if got != want {
		t.Errorf("url = %s, want %s", got, want)
	}
}

func TestGmnBackend環境変数だけで切り替わる(t *testing.T) {
	env := map[string]string{
		"GOOGLE_GENAI_USE_VERTEXAI": "true",
		"GOOGLE_CLOUD_PROJECT":      "env-proj",
		"GOOGLE_CLOUD_LOCATION":     "us-central1",
	}
	got := dryRunURL(t, t.TempDir(), env)
	want := "https://us-central1-aiplatform.googleapis.com/v1beta1/projects/env-proj/locations/us-central1/interactions"
	if got != want {
		t.Errorf("url = %s, want %s", got, want)
	}
	// 1 でも有効
	env["GOOGLE_GENAI_USE_VERTEXAI"] = "1"
	if got := dryRunURL(t, t.TempDir(), env); got != want {
		t.Errorf("USE_VERTEXAI=1 の url = %s", got)
	}
}

func TestGmnBackendGMN接頭辞の環境変数だけで切り替わる(t *testing.T) {
	env := map[string]string{
		"GMN_BACKEND":  "vertex",
		"GMN_PROJECT":  "gmn-proj",
		"GMN_LOCATION": "us-central1",
	}
	result := runGmn(t, t.TempDir(), env, "--no-interactive", "--no-keyring", "--dry-run", "-o", "json", "generate", "hi")
	if result.err != nil {
		t.Fatalf("generate --dry-run failed: %v\n%s", result.err, result.stderr)
	}
	want := "https://us-central1-aiplatform.googleapis.com/v1beta1/projects/gmn-proj/locations/us-central1/interactions"
	if !strings.Contains(result.stdout, want) {
		t.Errorf("url に %s が無い:\n%s", want, result.stdout)
	}
	// gmn 専用の名前で決めたときは、共有の名前を勧める Hint を出さない
	if strings.Contains(result.stderr, "Hint:") {
		t.Errorf("GMN_BACKEND なら Hint は不要:\n%s", result.stderr)
	}
}

func TestGmnBackendGMN接頭辞は共有の環境変数に勝つ(t *testing.T) {
	env := map[string]string{
		"GMN_BACKEND":               "gemini",
		"GOOGLE_GENAI_USE_VERTEXAI": "true",
		"GOOGLE_CLOUD_PROJECT":      "shared-proj",
	}
	if got := dryRunURL(t, t.TempDir(), env, "--api-key", "k"); got != "https://generativelanguage.googleapis.com/v1beta/interactions" {
		t.Errorf("GMN_BACKEND=gemini が GOOGLE_GENAI_USE_VERTEXAI に勝つはず: %s", got)
	}

	env = map[string]string{
		"GMN_BACKEND":           "vertex",
		"GMN_PROJECT":           "gmn-proj",
		"GMN_LOCATION":          "asia-northeast1",
		"GOOGLE_CLOUD_PROJECT":  "shared-proj",
		"GOOGLE_CLOUD_LOCATION": "us-central1",
	}
	want := "https://asia-northeast1-aiplatform.googleapis.com/v1beta1/projects/gmn-proj/locations/asia-northeast1/interactions"
	if got := dryRunURL(t, t.TempDir(), env); got != want {
		t.Errorf("GMN_PROJECT・GMN_LOCATION が共有の名前に勝つはず: %s", got)
	}
}

func TestGmnBackend共有の環境変数で決まったらGMN_BACKENDをHintで勧める(t *testing.T) {
	env := map[string]string{"GOOGLE_GENAI_USE_VERTEXAI": "true", "GOOGLE_CLOUD_PROJECT": "p"}
	result := runGmn(t, t.TempDir(), env, "--no-interactive", "--no-keyring", "--dry-run", "-o", "json", "generate", "hi")
	if result.err != nil {
		t.Fatalf("generate --dry-run failed: %v\n%s", result.err, result.stderr)
	}
	for _, want := range []string{"Hint:", "GOOGLE_GENAI_USE_VERTEXAI", "GMN_BACKEND"} {
		if !strings.Contains(result.stderr, want) {
			t.Errorf("stderr に %q が無い:\n%s", want, result.stderr)
		}
	}
	// stdout は機械が読むので汚さない
	if strings.Contains(result.stdout, "Hint:") {
		t.Errorf("Hint を stdout に出してはいけない:\n%s", result.stdout)
	}
}

func TestGmnBackend不正なGMN_BACKENDは終了コード2(t *testing.T) {
	result := runGmn(t, t.TempDir(), map[string]string{"GMN_BACKEND": "nope"}, "--no-interactive", "whoami")
	if result.err == nil || exitCodeOf(result.err) != 2 {
		t.Fatalf("err = %v, stderr = %s", result.err, result.stderr)
	}
}

func TestGmnBackend設定ファイルだけで切り替わる(t *testing.T) {
	home := t.TempDir()
	writeGmnConfig(t, home, "backend: vertex\nproject: cfg-proj\nlocation: europe-west4\n")
	got := dryRunURL(t, home, nil)
	want := "https://europe-west4-aiplatform.googleapis.com/v1beta1/projects/cfg-proj/locations/europe-west4/interactions"
	if got != want {
		t.Errorf("url = %s, want %s", got, want)
	}
}

func TestGmnBackendフラグは環境変数に環境変数は設定に勝つ(t *testing.T) {
	home := t.TempDir()
	writeGmnConfig(t, home, "backend: vertex\nproject: cfg-proj\nlocation: europe-west4\n")

	env := map[string]string{"GOOGLE_CLOUD_PROJECT": "env-proj", "GOOGLE_CLOUD_LOCATION": "us-central1"}
	got := dryRunURL(t, home, env)
	if want := "https://us-central1-aiplatform.googleapis.com/v1beta1/projects/env-proj/locations/us-central1/interactions"; got != want {
		t.Errorf("環境変数が設定に勝つはず: %s", got)
	}

	got = dryRunURL(t, home, env, "--project", "flag-proj", "--location", "global")
	if want := "https://aiplatform.googleapis.com/v1beta1/projects/flag-proj/locations/global/interactions"; got != want {
		t.Errorf("フラグが環境変数に勝つはず: %s", got)
	}

	// 設定が vertex でも、フラグで gemini に戻せる
	got = dryRunURL(t, home, nil, "--backend", "gemini", "--api-key", "k")
	if got != "https://generativelanguage.googleapis.com/v1beta/interactions" {
		t.Errorf("--backend gemini が設定に勝つはず: %s", got)
	}
	// 環境変数が false なら設定の vertex に勝つ
	got = dryRunURL(t, home, map[string]string{"GOOGLE_GENAI_USE_VERTEXAI": "false"}, "--api-key", "k")
	if got != "https://generativelanguage.googleapis.com/v1beta/interactions" {
		t.Errorf("USE_VERTEXAI=false が設定に勝つはず: %s", got)
	}
}

func TestGmnBackendVertexはAPIキーを送らずBearerとuserProjectを送る(t *testing.T) {
	var gotHeaders http.Header
	var gotPath string
	server := httptest.NewServer(onlyFromCLI(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeaders = r.Header.Clone()
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"i","status":"completed"}`)
	})))
	defer server.Close()

	// API key が環境変数・フラグのどちらにあっても送らない
	result := runGmn(t, t.TempDir(), map[string]string{"GEMINI_API_KEY": "SECRETKEY"},
		"--no-interactive", "--no-keyring", "--no-retries", "-o", "json",
		"--backend", "vertex", "--project", "my-proj", "--access-token", "tok-123", "--api-key", "SECRETKEY2",
		"--server-url", server.URL, "generate", "hi", "--stream=false")
	if result.err != nil {
		t.Fatalf("generate failed: %v\n%s", result.err, result.stderr)
	}
	if got := gotHeaders.Get("Authorization"); got != "Bearer tok-123" {
		t.Errorf("Authorization = %q", got)
	}
	if got := gotHeaders.Get("x-goog-user-project"); got != "my-proj" {
		t.Errorf("x-goog-user-project = %q", got)
	}
	if got := gotHeaders.Get("x-goog-api-key"); got != "" {
		t.Errorf("x-goog-api-key を送ってはいけない: %q", got)
	}
	// --server-url 明示ならスタブの URL にそのまま送る（Agent Platform の URL に書き換えない）
	if !strings.HasSuffix(gotPath, "/interactions") {
		t.Errorf("path = %s", gotPath)
	}
}

func TestGmnBackend明示のuserProjectはprojectより優先する(t *testing.T) {
	var got string
	server := httptest.NewServer(onlyFromCLI(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("x-goog-user-project")
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"i","status":"completed"}`)
	})))
	defer server.Close()
	result := runGmn(t, t.TempDir(), nil, "--no-interactive", "--no-keyring", "--no-retries", "-o", "json",
		"--backend", "vertex", "--project", "my-proj", "--user-project", "billing-proj", "--access-token", "t",
		"--server-url", server.URL, "generate", "hi", "--stream=false")
	if result.err != nil {
		t.Fatalf("generate failed: %v\n%s", result.err, result.stderr)
	}
	if got != "billing-proj" {
		t.Errorf("x-goog-user-project = %q", got)
	}
}

func TestGmnBackendGeminiAPIではAPIキーを送りBearerを送らない(t *testing.T) {
	var gotHeaders http.Header
	server := httptest.NewServer(onlyFromCLI(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeaders = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"i","status":"completed"}`)
	})))
	defer server.Close()
	result := runGmn(t, t.TempDir(), nil, "--no-interactive", "--no-keyring", "--no-retries", "-o", "json",
		"--api-key", "K1", "--server-url", server.URL, "generate", "hi", "--stream=false")
	if result.err != nil {
		t.Fatalf("generate failed: %v\n%s", result.err, result.stderr)
	}
	if gotHeaders.Get("x-goog-api-key") != "K1" || gotHeaders.Get("Authorization") != "" {
		t.Errorf("headers = %v", gotHeaders)
	}
}

func TestGmnBackendVertexでprojectが無いと設定方法を示して終了コード2(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "--no-interactive", "--no-keyring", "--backend", "vertex", "generate", "hi", "--dry-run")
	if result.err == nil {
		t.Fatal("project が無ければ失敗するはず")
	}
	if code := exitCodeOf(result.err); code != 2 {
		t.Errorf("終了コード = %d, want 2\n%s", code, result.stderr)
	}
	for _, want := range []string{"--project", "GMN_PROJECT", "gmn"} {
		if !strings.Contains(result.stderr, want) {
			t.Errorf("エラーに %q が無い:\n%s", want, result.stderr)
		}
	}
}

func TestGmnBackend不正なbackendは終了コード2(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "--no-interactive", "--backend", "nope", "whoami")
	if result.err == nil || exitCodeOf(result.err) != 2 {
		t.Fatalf("err = %v, stderr = %s", result.err, result.stderr)
	}
}

func TestGmnWhoamiがbackendとprojectとlocationを表示する(t *testing.T) {
	result := runGmn(t, t.TempDir(), map[string]string{"GOOGLE_CLOUD_PROJECT": "env-proj"},
		"--no-interactive", "--no-keyring", "--backend", "vertex", "whoami")
	if result.err != nil {
		t.Fatalf("whoami failed: %v\n%s", result.err, result.stderr)
	}
	for _, want := range []string{"vertex", "env-proj", "global"} {
		if !strings.Contains(result.stdout, want) {
			t.Errorf("whoami に %q が無い:\n%s", want, result.stdout)
		}
	}

	machine := runGmn(t, t.TempDir(), map[string]string{"GOOGLE_CLOUD_PROJECT": "env-proj"},
		"--no-interactive", "--no-keyring", "--backend", "vertex", "-o", "json", "whoami")
	var parsed struct {
		Backend map[string]map[string]any `json:"backend"`
	}
	if err := json.Unmarshal([]byte(machine.stdout), &parsed); err != nil {
		t.Fatalf("whoami -o json が JSON ではない: %v\n%s", err, machine.stdout)
	}
	if parsed.Backend["backend"]["value"] != "vertex" || parsed.Backend["project"]["value"] != "env-proj" || parsed.Backend["location"]["value"] != "global" {
		t.Errorf("backend = %v", parsed.Backend)
	}
}

func TestGmnWhoamiは既定でgeminiを表示する(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "--no-interactive", "--no-keyring", "whoami")
	if result.err != nil {
		t.Fatalf("whoami failed: %v\n%s", result.err, result.stderr)
	}
	if !strings.Contains(result.stdout, "gemini") {
		t.Errorf("whoami に backend が無い:\n%s", result.stdout)
	}
}

func TestGmn本家のgemini_apiにはbackendフラグが無い(t *testing.T) {
	result := runCLI(t, t.TempDir(), nil, "--no-interactive", "--backend", "vertex", "whoami")
	if result.err == nil {
		t.Fatal("本家に --backend が生えている")
	}
}

func exitCodeOf(err error) int {
	if ee, ok := err.(interface{ ExitCode() int }); ok {
		return ee.ExitCode()
	}
	return -1
}

func TestGmnBackendVertexでprojectが無くてもローカルのコマンドは動く(t *testing.T) {
	for _, args := range [][]string{{"whoami"}, {"version"}, {"configure", "--help"}, {"generate", "--help"}} {
		full := append([]string{"--no-interactive", "--no-keyring", "--backend", "vertex"}, args...)
		result := runGmn(t, t.TempDir(), nil, full...)
		if result.err != nil {
			t.Errorf("%v: project 未設定でも動くはず: %v\n%s", args, result.err, result.stderr)
		}
	}
	result := runGmn(t, t.TempDir(), nil, "--no-interactive", "--no-keyring", "--backend", "vertex", "whoami")
	if !strings.Contains(result.stdout, "vertex") || !strings.Contains(result.stdout, "unset") {
		t.Errorf("whoami が project 未設定を表示していない:\n%s", result.stdout)
	}
}

// agent-platform は vertex の別名。Google が Vertex AI を Gemini Enterprise Agent Platform に改名したため、
// 新しい名前でも同じ接続先に向く。表示（whoami）は従来どおり vertex に揃える。
func TestGmnBackendAgentPlatformはvertexの別名(t *testing.T) {
	want := "https://aiplatform.googleapis.com/v1beta1/projects/my-proj/locations/global/interactions"

	if got := dryRunURL(t, t.TempDir(), nil, "--backend", "agent-platform", "--project", "my-proj"); got != want {
		t.Errorf("--backend agent-platform の url = %s", got)
	}
	if got := dryRunURL(t, t.TempDir(), map[string]string{"GMN_BACKEND": "Agent-Platform", "GMN_PROJECT": "my-proj"}); got != want {
		t.Errorf("GMN_BACKEND=Agent-Platform の url = %s", got)
	}
	// Google Gen AI SDK の呼び名（BackendEnterprise）に合わせた enterprise も別名
	if got := dryRunURL(t, t.TempDir(), nil, "--backend", "enterprise", "--project", "my-proj"); got != want {
		t.Errorf("--backend enterprise の url = %s", got)
	}
	if got := dryRunURL(t, t.TempDir(), map[string]string{"GMN_BACKEND": "Enterprise", "GMN_PROJECT": "my-proj"}); got != want {
		t.Errorf("GMN_BACKEND=Enterprise の url = %s", got)
	}
	home := t.TempDir()
	writeGmnConfig(t, home, "backend: agent-platform\nproject: my-proj\n")
	if got := dryRunURL(t, home, nil); got != want {
		t.Errorf("設定ファイルの backend: agent-platform の url = %s", got)
	}

	machine := runGmn(t, t.TempDir(), nil,
		"--no-interactive", "--no-keyring", "--backend", "agent-platform", "--project", "my-proj", "-o", "json", "whoami")
	var parsed struct {
		Backend map[string]map[string]any `json:"backend"`
	}
	if err := json.Unmarshal([]byte(machine.stdout), &parsed); err != nil {
		t.Fatalf("whoami -o json が JSON ではない: %v\n%s", err, machine.stdout)
	}
	if parsed.Backend["backend"]["value"] != "vertex" {
		t.Errorf("whoami の backend は vertex に揃えるはず: %v", parsed.Backend)
	}
}

func TestGmnBackend不正なbackendの案内にagent_platformが出る(t *testing.T) {
	result := runGmn(t, t.TempDir(), nil, "--no-interactive", "--backend", "nope", "whoami")
	if exitCodeOf(result.err) != 2 || !strings.Contains(result.stderr, "agent-platform") || !strings.Contains(result.stderr, "enterprise") {
		t.Errorf("err = %v, stderr = %s", result.err, result.stderr)
	}
}

// GOOGLE_GENAI_USE_ENTERPRISE は Google Gen AI SDK が GOOGLE_GENAI_USE_VERTEXAI の後継として読む共有の名前。
// SDK と同じく、両方あれば ENTERPRISE を優先する。
func TestGmnBackend共有のGOOGLE_GENAI_USE_ENTERPRISEで切り替わる(t *testing.T) {
	env := map[string]string{"GOOGLE_GENAI_USE_ENTERPRISE": "true", "GOOGLE_CLOUD_PROJECT": "p"}
	result := runGmn(t, t.TempDir(), env, "--no-interactive", "--no-keyring", "--dry-run", "-o", "json", "generate", "hi")
	if result.err != nil {
		t.Fatalf("generate --dry-run failed: %v\n%s", result.err, result.stderr)
	}
	if !strings.Contains(result.stdout, "https://aiplatform.googleapis.com/v1beta1/projects/p/locations/global/interactions") {
		t.Errorf("Agent Platform に向くはず:\n%s", result.stdout)
	}
	for _, want := range []string{"Hint:", "GOOGLE_GENAI_USE_ENTERPRISE", "GMN_BACKEND"} {
		if !strings.Contains(result.stderr, want) {
			t.Errorf("stderr に %q が無い:\n%s", want, result.stderr)
		}
	}

	env = map[string]string{"GOOGLE_GENAI_USE_ENTERPRISE": "false", "GOOGLE_GENAI_USE_VERTEXAI": "true"}
	if got := dryRunURL(t, t.TempDir(), env, "--api-key", "k"); got != "https://generativelanguage.googleapis.com/v1beta/interactions" {
		t.Errorf("GOOGLE_GENAI_USE_ENTERPRISE=false が GOOGLE_GENAI_USE_VERTEXAI に勝つはず: %s", got)
	}

	env = map[string]string{"GMN_BACKEND": "gemini", "GOOGLE_GENAI_USE_ENTERPRISE": "true"}
	if got := dryRunURL(t, t.TempDir(), env, "--api-key", "k"); got != "https://generativelanguage.googleapis.com/v1beta/interactions" {
		t.Errorf("GMN_BACKEND が GOOGLE_GENAI_USE_ENTERPRISE に勝つはず: %s", got)
	}
}

// configure に --backend・--project・--location を渡すと設定ファイルに保存し、次の呼び出しはフラグなしで使う。
// npx で毎回フラグを付けずに済ませるための入口。別名は vertex にそろえて保存する。
func TestGmnConfigureでbackendとprojectとlocationを保存すると次の呼び出しで使われる(t *testing.T) {
	home := t.TempDir()
	result := runGmn(t, home, nil, "--no-interactive", "--no-keyring",
		"configure", "--backend", "agent-platform", "--project", "cfg-proj", "--location", "europe-west4")
	if result.err != nil {
		t.Fatalf("configure failed: %v\n%s", result.err, result.stderr)
	}
	body, err := os.ReadFile(filepath.Join(home, ".config", "gmn", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"backend: vertex", "project: cfg-proj", "location: europe-west4"} {
		if !strings.Contains(string(body), want) {
			t.Errorf("config.yaml に %q が無い:\n%s", want, body)
		}
	}
	got := dryRunURL(t, home, nil)
	want := "https://europe-west4-aiplatform.googleapis.com/v1beta1/projects/cfg-proj/locations/europe-west4/interactions"
	if got != want {
		t.Errorf("url = %s, want %s", got, want)
	}
}

// 空の値を渡すと、その項目を設定ファイルから消す。ほかの項目は残す。
func TestGmnConfigureで空のprojectを渡すとprojectだけ消える(t *testing.T) {
	home := t.TempDir()
	writeGmnConfig(t, home, "backend: vertex\nproject: old-proj\nlocation: us\n")
	result := runGmn(t, home, nil, "--no-interactive", "--no-keyring", "configure", "--project", "")
	if result.err != nil {
		t.Fatalf("configure failed: %v\n%s", result.err, result.stderr)
	}
	body, err := os.ReadFile(filepath.Join(home, ".config", "gmn", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "old-proj") || !strings.Contains(string(body), "backend: vertex") || !strings.Contains(string(body), "location: us") {
		t.Errorf("config.yaml:\n%s", body)
	}
}

// Agent Platform のとき、configure は Apply が内部で決めた api-version（location）・user-project（project）を保存しない。
// 保存すると、Gemini API に戻したときに URL が generativelanguage.googleapis.com/{location}/ に壊れる。
func TestGmnConfigureはAgentPlatformの内部の値を保存しない(t *testing.T) {
	home := t.TempDir()
	result := runGmn(t, home, map[string]string{"GMN_BACKEND": "vertex", "GMN_PROJECT": "env-proj", "GMN_LOCATION": "us"},
		"--no-interactive", "--no-keyring", "configure", "--default-output-format", "json")
	if result.err != nil {
		t.Fatalf("configure failed: %v\n%s", result.err, result.stderr)
	}
	body, err := os.ReadFile(filepath.Join(home, ".config", "gmn", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "api_version") || strings.Contains(string(body), "user_project") {
		t.Errorf("config.yaml に内部の値が保存された:\n%s", body)
	}
}
