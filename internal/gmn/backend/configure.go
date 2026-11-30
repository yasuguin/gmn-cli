package backend

import (
	"strings"

	"github.com/google-gemini/gemini-api-cli/internal/config"
	"github.com/google-gemini/gemini-api-cli/internal/flagutil"
	"github.com/google-gemini/gemini-api-cli/internal/gmn"
	"github.com/spf13/cobra"
)

// ConfigureKeys は configure が設定ファイルへ保存し、--clear で消せる fork の項目。フラグ名と同じ。
var ConfigureKeys = []string{"backend", "project", "location"}

// isSettingsCommand は設定を保存するだけのコマンド（configure）かを返す。本家が付ける注釈で見分ける。
func isSettingsCommand(cmd *cobra.Command) bool {
	return cmd.Annotations["speakeasy_settings_command"] == "true"
}

// ConfigureFlagsChanged は --backend・--project・--location のどれかが渡されたかを返す。
func ConfigureFlagsChanged(cmd *cobra.Command) bool {
	if !gmn.Enabled() {
		return false
	}
	for _, name := range ConfigureKeys {
		if _, changed := flagutil.GetStringFlag(cmd, name); changed {
			return true
		}
	}
	return false
}

// StoreConfigure は渡された --backend・--project・--location を cfg に入れる。
// backend は別名を vertex にそろえる（値の検査は Apply の Resolve が先に済ませている）。
// 前後の空白は落とし、空の値はその項目を消す。
func StoreConfigure(cmd *cobra.Command, cfg *config.Config) {
	if v, changed := flagutil.GetStringFlag(cmd, "backend"); changed {
		cfg.Backend = normalize(v)
	}
	if v, changed := flagutil.GetStringFlag(cmd, "project"); changed {
		cfg.Project = strings.TrimSpace(v)
	}
	if v, changed := flagutil.GetStringFlag(cmd, "location"); changed {
		cfg.Location = strings.TrimSpace(v)
	}
}

// IsConfigureKey は key が fork の項目かを返す。
func IsConfigureKey(key string) bool {
	for _, name := range ConfigureKeys {
		if key == name {
			return true
		}
	}
	return false
}

// ClearConfig は fork の項目を cfg から消す。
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

// Normalize は backend の値を保存する形（小文字、別名は vertex）にそろえる。
func Normalize(v string) string { return normalize(v) }

// IsValid は backend の値が gemini か vertex（別名を含む）かを返す。
func IsValid(v string) bool {
	n := normalize(v)
	return n == Gemini || n == Vertex
}
