package app

import (
	"testing"

	"github.com/spf13/cobra"
)

func fakeRoot() *cobra.Command {
	root := &cobra.Command{Use: "gmn"}
	for _, name := range []string{"generate", "feedback", "configure", "whoami", "version", "image"} {
		root.AddCommand(&cobra.Command{Use: name, Run: func(*cobra.Command, []string) {}})
	}
	return root
}

// 外へ送らないと約束している実行・機械が読む実行では、更新の問い合わせを始めない。
func TestOfflineRunは送らない約束の実行を見分ける(t *testing.T) {
	cases := []struct {
		args []string
		env  map[string]string
		want bool
	}{
		{[]string{"generate", "hi"}, nil, false},
		{[]string{"generate", "hi", "--dry-run"}, nil, true},
		{[]string{"--dry-run=true", "generate", "hi"}, nil, true},
		{[]string{"generate", "hi", "--agent-mode"}, nil, true},
		{[]string{"generate", "hi"}, map[string]string{"GEMINI_CLI_AGENT_MODE": "1"}, true},
		{[]string{"generate", "hi", "-o", "json"}, nil, true},
		{[]string{"generate", "hi", "--output-format=yaml"}, nil, true},
		{[]string{"generate", "hi", "-o", "pretty"}, nil, false},
		{[]string{"generate", "hi", "--jq", ".id"}, nil, true},
		{[]string{"feedback", "bug", "--title", "x"}, nil, true},
		{[]string{"configure", "--project", "p"}, nil, true},
		{[]string{"generate", "--", "--dry-run"}, nil, false}, // -- の後はプロンプトの文字
		// 見るだけの実行（help・版・使い方・スキーマ・whoami）も送らない
		{[]string{"--help"}, nil, true},
		{[]string{"generate", "-h"}, nil, true},
		{[]string{"--version"}, nil, true},
		{[]string{"version"}, nil, true},
		{[]string{"help", "generate"}, nil, true},
		{[]string{"generate", "--usage"}, nil, true},
		{[]string{"image", "--schema"}, nil, true},
		{[]string{"whoami"}, nil, true},
	}
	for _, c := range cases {
		getenv := func(k string) string { return c.env[k] }
		if got := offlineRun(fakeRoot(), c.args, getenv); got != c.want {
			t.Errorf("%v %v: got %v, want %v", c.args, c.env, got, c.want)
		}
	}
}
