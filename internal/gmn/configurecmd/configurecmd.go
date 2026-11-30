// Package configurecmd は本家の configure コマンドを包み、Agent Platform の接続先
// （backend・project・location）を保存・消去・フォームで設定できるようにする。
//
// 本家の internal/cli/configure.go は生成コードの真ん中にあり、本家を取り込むたびにぶつかりやすい。
// そこで本家のファイルには手を入れず、組み立て済みのコマンドの RunE を app から包む。
// fork の項目だけを扱い、本家の項目（api-key ほか）は本家の処理にそのまま渡す。
package configurecmd

import (
	"fmt"
	"io"
	"strings"

	"github.com/google-gemini/gemini-api-cli/internal/client"
	"github.com/google-gemini/gemini-api-cli/internal/config"
	"github.com/google-gemini/gemini-api-cli/internal/flagutil"
	"github.com/google-gemini/gemini-api-cli/internal/forms"
	"github.com/google-gemini/gemini-api-cli/internal/gmn"
	"github.com/google-gemini/gemini-api-cli/internal/gmn/backend"
	"github.com/google-gemini/gemini-api-cli/internal/gmn/banner"
	"github.com/google-gemini/gemini-api-cli/internal/interactive"
	"github.com/google-gemini/gemini-api-cli/internal/output"
	"github.com/google-gemini/gemini-api-cli/internal/usage"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// upstreamFlags は本家の configure が保存する項目のフラグ。これが 1 つでもあれば本家の処理に任せる。
var upstreamFlags = []string{"api-key", "access-token", "api-version", "api-revision", "user-project", "default-output-format"}

// upstreamClearKeys は本家の --clear が受け付ける項目。
var upstreamClearKeys = []string{"api-key", "access-token", "api-version", "api-revision", "user-project", "default-output-format"}

// Wrap は root の configure を包む。configure が無ければ何もしない。
func Wrap(root *cobra.Command) {
	cmd, _, err := root.Find([]string{"configure"})
	if err != nil || cmd == nil || cmd == root || cmd.RunE == nil {
		return
	}
	orig := cmd.RunE
	cmd.Example += "\n  " + gmn.Name + " configure --backend vertex --project my-project"
	if cmd.Annotations != nil && cmd.Annotations["speakeasy_help_settings"] != "" {
		cmd.Annotations["speakeasy_help_settings"] += "," + strings.Join(backend.ConfigureKeys, ",")
	}
	if f := cmd.Flags().Lookup("clear"); f != nil {
		f.Usage += ", " + strings.Join(backend.ConfigureKeys, ", ")
	}
	cmd.RunE = func(c *cobra.Command, args []string) error {
		if usage.UsageRequested(c) || client.IsDryRun(c) {
			return orig(c, args)
		}
		forkClear, upstreamClearLeft, err := splitClear(c)
		if err != nil {
			return err
		}
		forkGiven := backend.ConfigureFlagsChanged(c) || len(forkClear) > 0
		upstreamGiven := flagutil.AnyFlagChanged(c, upstreamFlags...) || upstreamClearLeft

		if !forkGiven {
			// 本家がフォームを開くときは、その前に fork の欄を尋ねる。開くかどうかは本家と同じ条件で決める
			// （--default-output-format と --clear はフォームを開かない）。
			mode := interactive.Resolve(c).SetupFormMode(upstreamGiven)
			if mode != interactive.FormOff && !flagutil.AnyFlagChanged(c, "default-output-format", "clear") {
				writeLogo(c.ErrOrStderr(), mode)
				if err := askForkSettings(c, mode == interactive.FormAccessible); err != nil {
					return err
				}
			}
			return orig(c, args)
		}

		cfg := currentConfig()
		backend.StoreConfigure(c, cfg)
		for _, key := range forkClear {
			backend.ClearConfig(cfg, key)
		}
		if upstreamGiven {
			// 本家の処理が同じ設定を読み直して保存できるよう、先に保存して手元の設定に反映しておく。
			if err := config.SaveConfig(cfg); err != nil {
				return fmt.Errorf("failed to save configuration: %w", err)
			}
			if !output.IsMachineMode(c) {
				for _, key := range forkClear {
					fmt.Fprintf(c.OutOrStdout(), "Cleared --%s\n", key)
				}
			}
			return orig(c, args)
		}
		return saveAndReport(c, cfg, forkClear)
	}
}

// writeLogo は、端末で configure のフォームを開くときだけ、その上に Gmn CLI のロゴを出す。
// 人が初めて設定する画面なので、ここだけで名前を見せる。読み上げ向けのフォームではブロック文字が意味をなさず、
// フォームを開かない実行(エージェント・CI・パイプ)の出力は汚さない。stdout には書かない。
func writeLogo(w io.Writer, mode interactive.FormMode) {
	if mode != interactive.FormTUI {
		return
	}
	fmt.Fprint(w, banner.Text()+"\n")
}

// splitClear は --clear から fork の項目を抜き出し、残りを本家の --clear に戻す。
// どちらの項目でもない値は、両方の選択肢を示して止める。
func splitClear(c *cobra.Command) (fork []string, upstreamLeft bool, err error) {
	f := c.Flags().Lookup("clear")
	if f == nil || !f.Changed {
		return nil, false, nil
	}
	values, _ := c.Flags().GetStringSlice("clear")
	var rest []string
	for _, name := range values {
		key := strings.TrimPrefix(strings.TrimSpace(name), "--")
		switch {
		case backend.IsConfigureKey(key):
			fork = append(fork, key)
		case contains(upstreamClearKeys, key):
			rest = append(rest, name)
		default:
			return nil, false, flagutil.WithCLIValidation(fmt.Errorf("invalid --clear %q; options: %s", name,
				strings.Join(append(append([]string{}, upstreamClearKeys...), backend.ConfigureKeys...), ", ")))
		}
	}
	if sv, ok := f.Value.(pflag.SliceValue); ok {
		if err := sv.Replace(rest); err != nil {
			return nil, false, err
		}
	}
	if len(rest) == 0 {
		f.Changed = false
	}
	return fork, len(rest) > 0, nil
}

// askForkSettings は fork の欄（backend・project・location）を尋ね、入力があった項目だけを保存する。
// 空のまま進めた項目は変えない。
func askForkSettings(c *cobra.Command, accessible bool) error {
	cfg := currentConfig()
	var be, project, location string
	var backendField *forms.Field
	if accessible {
		backendField = forms.NewInput(&be).
			Placeholder(placeholder(cfg.Backend, backend.Gemini)).
			Validate(func(v string) error {
				if v == "" || backend.IsValid(v) {
					return nil
				}
				return fmt.Errorf("use %q or %q", backend.Gemini, backend.Vertex)
			})
	} else {
		backendField = forms.NewSelect(&be,
			forms.NewOption("Keep current ("+placeholder(cfg.Backend, backend.Gemini)+")", ""),
			forms.NewOption("gemini: Gemini API (API key)", backend.Gemini),
			forms.NewOption("vertex: Agent Platform (gcloud sign-in, ADC)", backend.Vertex),
		)
	}
	page := forms.NewPage("Backend",
		backendField.
			Title("Backend to call: gemini (Gemini API) or vertex (Agent Platform, formerly Vertex AI)").
			Description("--backend"),
		forms.NewInput(&project).
			Title("Google Cloud project for Agent Platform").
			Description("--project").
			Placeholder(cfg.Project),
		forms.NewInput(&location).
			Title("Agent Platform location").
			Description("--location").
			Placeholder(placeholder(cfg.Location, backend.DefaultLocation)),
	)
	if err := forms.New(page).Accessible(accessible).IO(c.InOrStdin(), c.OutOrStdout()).Run(); err != nil {
		return fmt.Errorf("configure: %w", err)
	}
	changed := false
	if v := strings.TrimSpace(be); v != "" {
		cfg.Backend = backend.Normalize(v)
		changed = true
	}
	if v := strings.TrimSpace(project); v != "" {
		cfg.Project = v
		changed = true
	}
	if v := strings.TrimSpace(location); v != "" {
		cfg.Location = v
		changed = true
	}
	if !changed {
		return nil
	}
	// 本家のフォームはこの後に同じ設定を読み直して保存する。先に保存して手元の設定にも反映する。
	if err := config.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}
	return nil
}

// saveAndReport は fork の項目だけが渡されたときに保存し、本家の configure と同じ形で結果を出す。
func saveAndReport(c *cobra.Command, cfg *config.Config, cleared []string) error {
	defer output.PinOutputFormat(c)()
	if err := config.SaveConfig(cfg); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}
	if output.IsMachineMode(c) {
		result := map[string]any{"config_file": config.GetConfigPath(), "keychain_stored": false}
		if len(cleared) > 0 {
			result["cleared"] = cleared
		}
		return output.LocalResult(c, result)
	}
	out := c.OutOrStdout()
	for _, key := range cleared {
		fmt.Fprintf(out, "Cleared --%s\n", key)
	}
	fmt.Fprintf(out, "Configuration saved to %s\n", config.GetConfigPath())
	return nil
}

func currentConfig() *config.Config {
	if cfg := config.GetConfig(); cfg != nil {
		return cfg
	}
	return &config.Config{}
}

func placeholder(v, def string) string {
	if v != "" {
		return v
	}
	return def
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
