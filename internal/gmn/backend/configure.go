package backend

import (
	"github.com/google-gemini/gemini-api-cli/internal/config"
	"github.com/google-gemini/gemini-api-cli/internal/flagutil"
	"github.com/google-gemini/gemini-api-cli/internal/gmn"
	"github.com/spf13/cobra"
)

// configureFlags は configure が設定ファイルへ保存する fork のフラグ。
var configureFlags = []string{"backend", "project", "location"}

// isSettingsCommand は設定を保存するだけのコマンド（configure）かを返す。本家が付ける注釈で見分ける。
func isSettingsCommand(cmd *cobra.Command) bool {
	return cmd.Annotations["speakeasy_settings_command"] == "true"
}

// ConfigureFlagsChanged は configure に --backend・--project・--location のどれかが渡されたかを返す。
// 渡されたときは、本家のほかのフラグと同じくフォームを開かずに保存する。
func ConfigureFlagsChanged(cmd *cobra.Command) bool {
	if !gmn.Enabled() {
		return false
	}
	for _, name := range configureFlags {
		if _, changed := flagutil.GetStringFlag(cmd, name); changed {
			return true
		}
	}
	return false
}

// StoreConfigure は渡された --backend・--project・--location を cfg に入れ、1 つでも入れたら true を返す。
// backend は別名を vertex にそろえて保存する（値の検査は Apply の Resolve が先に済ませている）。
// 空の値はその項目を消す。npx で毎回フラグを付けずに済ませるための入口。
func StoreConfigure(cmd *cobra.Command, cfg *config.Config) bool {
	if !gmn.Enabled() {
		return false
	}
	stored := false
	if v, changed := flagutil.GetStringFlag(cmd, "backend"); changed {
		cfg.Backend = normalize(v)
		stored = true
	}
	if v, changed := flagutil.GetStringFlag(cmd, "project"); changed {
		cfg.Project = v
		stored = true
	}
	if v, changed := flagutil.GetStringFlag(cmd, "location"); changed {
		cfg.Location = v
		stored = true
	}
	return stored
}

// ConfigureExample は configure の例に足す行。fork でないときは空。
func ConfigureExample() string {
	if !gmn.Enabled() {
		return ""
	}
	return "\n  " + gmn.Name + " configure --backend vertex --project my-project"
}

// IsClearKey は configure --clear で消せる fork の項目（backend・project・location）かを返す。
func IsClearKey(key string) bool {
	if !gmn.Enabled() {
		return false
	}
	for _, name := range configureFlags {
		if key == name {
			return true
		}
	}
	return false
}

// ClearConfig は configure --clear で選ばれた fork の項目を cfg から消す。
func ClearConfig(cfg *config.Config, key string) {
	switch key {
	case "backend":
		cfg.Backend = ""
	case "project":
		cfg.Project = ""
	case "location":
		cfg.Location = ""
	}
}

// ClearOptionsSuffix は configure --clear の選択肢の一覧に足す fork の項目。fork でないときは空。
func ClearOptionsSuffix() string {
	if !gmn.Enabled() {
		return ""
	}
	return ", backend, project, location"
}
