package contract_test

import (
	"strings"
	"testing"
)

// gmn の寄付の導線の契約。使用の邪魔にならないよう、root の --help の末尾にだけ 1 行出す。

const supportURL = "https://buymeacoffee.com/yasuguin"

func TestGmnRootのhelpにだけ寄付の1行が出る(t *testing.T) {
	root := runGmn(t, t.TempDir(), nil, "--no-keyring", "--help")
	if root.err != nil {
		t.Fatalf("--help failed: %v\n%s", root.err, root.stderr)
	}
	if n := strings.Count(root.stdout, supportURL); n != 1 {
		t.Errorf("root の --help に寄付の URL が %d 回ある（1 回のはず）:\n%s", n, root.stdout)
	}

	for _, args := range [][]string{{"generate", "--help"}, {"--version"}, {"--help-global"}, {"--usage"}} {
		result := runGmn(t, t.TempDir(), nil, append([]string{"--no-keyring"}, args...)...)
		if strings.Contains(result.stdout+result.stderr, supportURL) {
			t.Errorf("%v に寄付の URL を出してはいけない:\n%s", args, result.stdout)
		}
	}
}

// root の --help だけを見た人が、Google の公式の窓口や必要な支払いと誤解しないようにする。
func TestGmnRootのhelpは非公式のforkであることと寄付が任意であることを示す(t *testing.T) {
	root := runGmn(t, t.TempDir(), nil, "--no-keyring", "--help")
	if root.err != nil {
		t.Fatalf("--help failed: %v\n%s", root.err, root.stderr)
	}
	for _, want := range []string{"not affiliated with Google", "(optional)"} {
		if !strings.Contains(root.stdout, want) {
			t.Errorf("root の --help に %q が無い:\n%s", want, root.stdout)
		}
	}
}
