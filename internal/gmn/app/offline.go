package app

import (
	"strings"

	"github.com/spf13/cobra"
)

// localCommands は外へ送らないコマンド。feedback は --submit が無ければ何も送らないと約束しているので、
// 更新の問い合わせも始めない（--submit のときも、起票とは別の通信を増やさない）。
// help・version・whoami は見るだけで送るものが無いので、同じく問い合わせない。
var localCommands = map[string]bool{"feedback": true, "configure": true, "help": true, "version": true, "whoami": true}

// offlineRun は、外へ送らないと約束しているか機械が読む実行かを、実行の前に引数から判断する。
// 真なら更新の問い合わせ（api.github.com）を始めない。フラグはまだ解析されていないので、引数を直接見る。
func offlineRun(root *cobra.Command, args []string, getenv func(string) string) bool {
	if getenv("GEMINI_CLI_AGENT_MODE") != "" {
		return true
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			break
		}
		name, value, hasValue := strings.Cut(a, "=")
		switch name {
		case "--help", "-h", "--version", "-v", "--usage", "--schema", "--help-global":
			return true
		case "--dry-run", "--agent-mode":
			if !hasValue || value == "true" || value == "1" {
				return true
			}
		case "--jq", "-q":
			return true
		case "-o", "--output-format":
			if !hasValue && i+1 < len(args) {
				value = args[i+1]
			}
			if value != "" && value != "pretty" {
				return true
			}
		}
	}
	// cobra の help コマンドは実行のときに足されるので、実行前の Find では見つからない。先頭の語で見る。
	if len(args) > 0 && args[0] == "help" {
		return true
	}
	cmd, _, err := root.Find(args)
	for c := cmd; err == nil && c != nil; c = c.Parent() {
		if localCommands[c.Name()] {
			return true
		}
	}
	return false
}
