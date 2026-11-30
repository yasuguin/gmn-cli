// Package backend は gmn の接続先（Gemini API / Agent Platform）の解決を担う。
//
// Agent Platform（旧 Vertex AI）の URL は本家の
// "{server-url}/{api-version}/interactions" の形に収まるので、
// --server-url に "https://{host}/v1beta1/projects/{project}/locations"、
// --api-version に location を入れて本家の仕組み（SDK と custom/rawhttp の両方）に載せる。
// 本家のコードは接続先を知らずに済み、差分は Apply を呼ぶ 1 行で済む。
package backend

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"

	"github.com/google-gemini/gemini-api-cli/internal/config"
	"github.com/google-gemini/gemini-api-cli/internal/flagutil"
	"github.com/google-gemini/gemini-api-cli/internal/gmn"
	"github.com/spf13/cobra"
)

const (
	// Gemini は既定の接続先（Gemini Developer API）。
	Gemini = "gemini"
	// Vertex は Agent Platform（旧 Vertex AI）。CLI の値は公式 SDK に合わせて vertex。
	Vertex = "vertex"
	// AgentPlatformAlias は Vertex の別名。Google が Vertex AI を Gemini Enterprise Agent Platform に
	// 改名したため、新しい名前でも受け付ける。解決後は Vertex に揃え、whoami などの表示は変えない。
	AgentPlatformAlias = "agent-platform"
	// EnterpriseAlias も Vertex の別名。Google Gen AI SDK が改名後の接続先を BackendEnterprise と呼ぶのに合わせる。
	EnterpriseAlias = "enterprise"

	// DefaultLocation は location を指定しなかったときの値。
	DefaultLocation = "global"

	// APIVersion は Agent Platform の Interactions API の版。
	APIVersion = "v1beta1"

	// EnvBackend・EnvProject・EnvLocation は gmn だけが読む環境変数。
	// 共有の名前（Google Gen AI SDK・gcloud のクライアントライブラリも読む）より優先する。
	EnvBackend  = "GMN_BACKEND"
	EnvProject  = "GMN_PROJECT"
	EnvLocation = "GMN_LOCATION"

	// sharedUseEnterpriseEnv・sharedUseVertexEnv は Google Gen AI SDK と共有の名前。gmn 専用の名前が無いときだけ読む。
	// ENTERPRISE は改名後に SDK が足した後継の名前で、SDK と同じく両方あれば ENTERPRISE を優先する。
	sharedUseEnterpriseEnv = "GOOGLE_GENAI_USE_ENTERPRISE"
	sharedUseVertexEnv     = "GOOGLE_GENAI_USE_VERTEXAI"
)

// Settings は解決済みの接続先。Source は "flag"・"env"・"config"・"default"・"unset"。
type Settings struct {
	Backend, BackendSource string
	// BackendEnv は BackendSource が "env" のときに値を取った環境変数の名前。
	BackendEnv               string
	Project, ProjectSource   string
	Location, LocationSource string
}

// IsVertex は Agent Platform が選ばれているかを返す。
func (s Settings) IsVertex() bool { return s.Backend == Vertex }

// Host は Agent Platform のホスト名。global は location を付けない。
// マルチリージョンの us・eu は、単一リージョンの <location>-aiplatform とは別の形の
// aiplatform.<location>.rep のホストになる（<location>-aiplatform に送ると 404 の HTML が返る）。
// Interactions API が受け付けるのは global・us・eu だけで、単一リージョンはサーバーが 400 で拒否する。
func (s Settings) Host() string {
	switch s.Location {
	case DefaultLocation:
		return "aiplatform.googleapis.com"
	case "us", "eu":
		return "aiplatform." + s.Location + ".rep.googleapis.com"
	}
	return s.Location + "-aiplatform.googleapis.com"
}

// ServerURL は本家の server-url に渡す値。末尾の "/locations" の後ろに api-version（= location）が続く。
func (s Settings) ServerURL() string {
	return "https://" + s.Host() + "/" + APIVersion + "/projects/" + s.Project + "/locations"
}

var current atomic.Pointer[Settings]

// Current は最後に Apply した設定を返す。Apply 前は nil。
func Current() *Settings { return current.Load() }

// RegisterFlags は --backend・--project・--location を足す。fork でないときは何もしない。
func RegisterFlags(root *cobra.Command) {
	if !gmn.Enabled() {
		return
	}
	pf := root.PersistentFlags()
	pf.String("backend", "", "Backend to call: gemini (Gemini API, default) or vertex (Agent Platform; agent-platform and enterprise also work). env: GMN_BACKEND (or GOOGLE_GENAI_USE_ENTERPRISE=true / GOOGLE_GENAI_USE_VERTEXAI=true), config: backend")
	pf.String("project", "", "Google Cloud project for --backend vertex (env: GMN_PROJECT or GOOGLE_CLOUD_PROJECT, config: project)")
	pf.String("location", "", "Agent Platform location for --backend vertex (env: GMN_LOCATION or GOOGLE_CLOUD_LOCATION, config: location; default: global)")
	for _, name := range []string{"backend", "project", "location"} {
		_ = pf.SetAnnotation(name, "speakeasy:group", []string{"API Parameters"})
	}
}

// Resolve は接続先を フラグ > 環境変数 > 設定ファイル > 既定 の順で解決する。
// Gemini API か Agent Platform かは、値が無い限り自動では判定しない。
func Resolve(cmd *cobra.Command) (Settings, error) {
	var s Settings
	if v, changed := flagutil.GetStringFlag(cmd, "backend"); changed && v != "" {
		s.Backend, s.BackendSource = normalize(v), "flag"
	} else if v := normalize(os.Getenv(EnvBackend)); v != "" {
		s.Backend, s.BackendSource, s.BackendEnv = v, "env", EnvBackend
	} else if v := parseUseVertexEnv(os.Getenv(sharedUseEnterpriseEnv)); v != "" {
		s.Backend, s.BackendSource, s.BackendEnv = v, "env", sharedUseEnterpriseEnv
	} else if v := parseUseVertexEnv(os.Getenv(sharedUseVertexEnv)); v != "" {
		s.Backend, s.BackendSource, s.BackendEnv = v, "env", sharedUseVertexEnv
	} else if v := config.GetConfigValue("backend"); v != "" {
		s.Backend, s.BackendSource = normalize(v), "config"
	} else {
		s.Backend, s.BackendSource = Gemini, "default"
	}
	if s.Backend != Gemini && s.Backend != Vertex {
		from := s.BackendSource
		if s.BackendEnv != "" {
			from = s.BackendEnv
		}
		return s, flagutil.WithCLIValidation(fmt.Errorf("invalid backend %q (from %s): use %q or %q (or its aliases %q, %q)", s.Backend, from, Gemini, Vertex, AgentPlatformAlias, EnterpriseAlias))
	}

	s.Project, s.ProjectSource = pick(cmd, "project", []string{EnvProject, "GOOGLE_CLOUD_PROJECT"}, "")
	s.Location, s.LocationSource = pick(cmd, "location", []string{EnvLocation, "GOOGLE_CLOUD_LOCATION"}, DefaultLocation)
	return s, nil
}

// pick は envs を先頭から見る。gmn 専用の名前を先に置き、共有の名前より優先させる。
func pick(cmd *cobra.Command, flag string, envs []string, def string) (string, string) {
	if v, changed := flagutil.GetStringFlag(cmd, flag); changed && v != "" {
		return strings.TrimSpace(v), "flag"
	}
	for _, env := range envs {
		if v := strings.TrimSpace(os.Getenv(env)); v != "" {
			return v, "env"
		}
	}
	if v := strings.TrimSpace(config.GetConfigValue(flag)); v != "" {
		return v, "config"
	}
	if def != "" {
		return def, "default"
	}
	return "", "unset"
}

// normalize は backend の値を小文字にそろえ、別名 agent-platform・enterprise を vertex に読み替える。
func normalize(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == AgentPlatformAlias || v == EnterpriseAlias {
		return Vertex
	}
	return v
}

// parseUseVertexEnv は共有の GOOGLE_GENAI_USE_ENTERPRISE・GOOGLE_GENAI_USE_VERTEXAI を backend 値にする。
// true/1 は vertex、false/0 は gemini（設定ファイルの vertex を環境変数で戻せる）、それ以外は未指定。
func parseUseVertexEnv(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "1":
		return Vertex
	case "false", "0":
		return Gemini
	}
	return ""
}

// Apply は接続先を解決し、Agent Platform なら本家の仕組みが読むフラグ値へ落とす。
// 本家の PersistentPreRunE から呼ぶ。fork でないとき・Gemini API のときは何も変えない。
func Apply(cmd *cobra.Command) error {
	if !gmn.Enabled() {
		return nil
	}
	s, err := Resolve(cmd)
	if err != nil {
		return err
	}
	current.Store(&s)
	// 共有の名前は Google Gen AI SDK 向けに export されていることがあり、gmn の接続先が意図せず変わる。
	// 実行のたびに読むエージェントにも届くよう stderr に出す（stdout は機械が読むので汚さない）。
	if s.BackendEnv == sharedUseEnterpriseEnv || s.BackendEnv == sharedUseVertexEnv {
		fmt.Fprintf(cmd.ErrOrStderr(), "Hint: backend %s was taken from %s, which the Google Gen AI SDK also reads. To set gmn only, use %s=%s instead.\n",
			s.Backend, s.BackendEnv, EnvBackend, s.Backend)
	}
	adcPending.Store(false)
	projectMissing.Store(false)
	gmn.SetAPIKeyDisabled(s.IsVertex())
	if !s.IsVertex() {
		return nil
	}
	// configure は変更済みのフラグを設定ファイルへ保存する。ここで api-version・user-project を
	// 書き換えると、利用者が渡していない値（location・project）まで保存され、Gemini API に戻したときに URL が壊れる。
	if isSettingsCommand(cmd) {
		return nil
	}
	// project の要求は最初のリクエストまで遅らせる。whoami・configure・version・--schema のように
	// リクエストを送らないコマンドは project が無くても動かす（WrapHTTPClient が送る直前に止める）。
	projectMissing.Store(s.Project == "")

	// --server-url を明示したときはテストのスタブなどへの送り先を優先し、URL は組み立てない。
	if _, changed := flagutil.GetStringFlag(cmd, "server-url"); !changed {
		if err := cmd.Flags().Set("server-url", s.ServerURL()); err != nil {
			return err
		}
		if err := cmd.Flags().Set("api-version", s.Location); err != nil {
			return err
		}
	}
	// access-token の明示（フラグ・環境変数・keyring・設定）が無ければ ADC に任せる。
	// 読み出しは最初のリクエストまで遅らせ、whoami や configure のようにリクエストを送らない
	// コマンドが ADC の有無で失敗しないようにする（トークンはリクエストごとに WrapHTTPClient が付ける）。
	_, tokenSource := config.ResolveRequestSecurityCredential(cmd, "access-token")
	adcPending.Store(tokenSource == "unset")
	// 課金・クォータの project は、明示（フラグ・環境変数・設定）が無ければ project に揃える。
	if _, changed := flagutil.GetStringFlag(cmd, "user-project"); !changed && config.GetString("user-project") == "" && s.Project != "" {
		if err := cmd.Flags().Set("user-project", s.Project); err != nil {
			return err
		}
	}
	return nil
}

type missingProjectError struct{}

func (missingProjectError) Error() string {
	return "--backend vertex needs a Google Cloud project: pass --project, set GMN_PROJECT, or save it with `" + gmn.Name + " configure --project <id>` in " +
		config.GetConfigPath() + " (run `" + gmn.Name + " whoami` to see the resolved backend)"
}

// WhoamiInfo は whoami 用に backend・project・location と取得元を返す。
func WhoamiInfo(cmd *cobra.Command) (map[string]any, []Row) {
	s, err := Resolve(cmd)
	if err != nil {
		s = Settings{Backend: Gemini, BackendSource: "default", Location: DefaultLocation, LocationSource: "default", ProjectSource: "unset"}
	}
	rows := []Row{
		{Name: "backend", Source: s.BackendSource, Value: s.Backend},
		{Name: "project", Source: s.ProjectSource, Value: s.Project},
		{Name: "location", Source: s.LocationSource, Value: s.Location},
	}
	if s.IsVertex() {
		rows = append(rows, authRow(cmd))
	}
	info := map[string]any{}
	for _, r := range rows {
		entry := map[string]any{"source": r.Source, "value": r.Value}
		for k, v := range r.Extra {
			entry[k] = v
		}
		info[r.Name] = entry
	}
	return info, rows
}

// authRow は認証の出どころ。明示の access-token（トークン本体は出さない）か ADC。
func authRow(cmd *cobra.Command) Row {
	if _, source := config.ResolveRequestSecurityCredential(cmd, "access-token"); source != "unset" {
		return Row{Name: "auth", Source: source, Value: "access-token"}
	}
	origin := findADCOrigin()
	return Row{Name: "auth", Source: authADC, Value: origin.text(), Extra: map[string]any{"adc": origin.fields()}}
}

// AnnotateWhoami は whoami の機械可読出力に backend を足す。fork でないときは何もしない。
func AnnotateWhoami(cmd *cobra.Command, info map[string]any) {
	if !gmn.Enabled() {
		return
	}
	info["backend"], _ = WhoamiInfo(cmd)
}

// Row は whoami の 1 行。Extra は機械可読出力だけに足す項目。
type Row struct {
	Name, Source, Value string
	Extra               map[string]any
}

// PrintWhoami は whoami の人間向け出力に Backend 節を出す。fork でないときは何も出さない。
func PrintWhoami(out io.Writer, cmd *cobra.Command) {
	if !gmn.Enabled() {
		return
	}
	_, rows := WhoamiInfo(cmd)
	fmt.Fprintln(out, "Backend:")
	for _, r := range rows {
		name := "--" + r.Name
		if r.Name == "auth" {
			name = "auth" // フラグではない
		}
		fmt.Fprintf(out, "  %-27s [%-7s] %s\n", name, r.Source, r.Value)
	}
	fmt.Fprintln(out)
}
