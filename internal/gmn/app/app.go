// Package app は gmn の起動処理。本家の cli パッケージを呼び出す前に、
// 設定の場所・出力のコマンド名を fork 用に切り替える。
package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/google-gemini/gemini-api-cli/internal/cli"
	"github.com/google-gemini/gemini-api-cli/internal/clierrors"
	"github.com/google-gemini/gemini-api-cli/internal/config"
	"github.com/google-gemini/gemini-api-cli/internal/gmn"
	"github.com/google-gemini/gemini-api-cli/internal/gmn/configurecmd"
	"github.com/google-gemini/gemini-api-cli/internal/gmn/feedback"
	"github.com/google-gemini/gemini-api-cli/internal/gmn/notice"
	"github.com/google-gemini/gemini-api-cli/internal/output"
	"github.com/google-gemini/gemini-api-cli/internal/usage"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// Run は gmn を実行して終了コードを返す。
func Run(args []string, stdout, stderr io.Writer) int {
	gmn.Enable()
	// 本家は PersistentPreRunE と --help 時の認証確認で config.Init("gemini-api", ...) を呼ぶが、
	// Init は最初の 1 回だけ効くので、先に fork 用の名前で呼んで設定の場所とキーチェーンのサービス名を分ける。
	// 環境変数の接頭辞 GEMINI は GEMINI_API_KEY などの互換のため変えない。
	// エラーは保存され、本家側の Init が同じエラーを返す。
	_ = config.Init(gmn.Name, "GEMINI")

	root, err := cli.NewRootCommand()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	// NewRootCommand の後に足すので、--usage の差し込み（本家は組み立ての最後に全コマンドへ掛ける）を自分で掛ける。
	// configure は本家のファイルを触らずに包み、Agent Platform の接続先も保存・消去・フォームで設定できるようにする。
	configurecmd.Wrap(root)

	fb := feedback.NewCommand(cli.Version)
	root.AddCommand(fb)
	usage.Intercept(fb)

	// 本家の文面は gemini-api を直書きしているので、出力の手前で置き換える。
	errW := gmn.NewWriter(stderr)
	outW := gmn.NewWriter(stdout)
	root.SetErr(errW)
	if gmn.StdoutIsDocs(root, args) {
		root.SetOut(outW)
	} else {
		root.SetOut(stdout)
	}
	defer errW.Flush()
	defer outW.Flush()

	ctx, stop := cli.InterruptContext(context.Background())
	defer stop()

	// お知らせは端末で人が使うときだけ。更新の問い合わせ（1 日 1 回）はコマンドと並行して走らせる。
	var updates *notice.UpdateCheck
	statePath := notice.StatePath(config.GetConfigPath())
	// 補完（completion・__complete）は実行の前に分かるので、問い合わせも始めない。
	// 外へ送らないと約束している実行（--dry-run・feedback の下書き・configure）や機械が読む実行
	// （--agent-mode・-o json・--jq）でも、問い合わせを始めない。
	allowed := notice.Allowed(os.Getenv, isTerminal(stderr), gmn.Version) && !isCompletion(root, args) && !offlineRun(root, args, os.Getenv)
	if allowed {
		updates = notice.StartUpdateCheck(statePath, gmn.Version, time.Now(), notice.GitHubAPI)
	}

	err = cli.ExecuteRoot(ctx, root, args)
	if allowed {
		// 問い合わせが走っていれば（1 日 1 回）、表示しない実行でも結果を最大 DefaultWait だけ待って保存する。
		// 待たずに終わると、その日の結果を失う。
		updates.Wait(notice.DefaultWait)
	}
	if err == nil && allowed && humanRun(root, args) {
		// 同じ実行で 2 つは出さない。版が上がった直後は What's new を優先する。
		if !notice.WhatsNew(errW, statePath, gmn.Version) {
			exe, _ := os.Executable()
			if resolved, rerr := filepath.EvalSymlinks(exe); rerr == nil {
				exe = resolved
			}
			updates.Notify(errW, exe, runtime.GOOS, time.Now())
		}
	}
	// agent skill は入れた時点の写しのままなので、古ければ更新のコマンドを示す（1 日 1 回、エージェントの中でも出す）。
	if !strings.HasSuffix(gmn.Version, "-dev") && !isCompletion(root, args) {
		home, _ := os.UserHomeDir()
		cwd, _ := os.Getwd()
		notice.SkillHint(errW, statePath, time.Now(), os.Getenv, home, cwd)
	}
	if err != nil {
		var rendered interface{ Rendered() bool }
		if !errors.As(err, &rendered) || !rendered.Rendered() {
			fmt.Fprintln(errW, config.ScrubSecrets(err.Error()))
		}
		return clierrors.ExitCode(err)
	}
	return 0
}

// isTerminal は w が端末かを返す。
func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// humanRun は、実行したコマンドが人に向けたものかを返す（コマンドを走らせた後に分かる条件）。
// agent mode・機械向けの出力（-o json・--jq）・シェルの補完ではお知らせを出さない。
func humanRun(root *cobra.Command, args []string) bool {
	if output.IsAgentMode() || isCompletion(root, args) {
		return false
	}
	cmd, _, err := root.Find(args)
	return err == nil && cmd != nil && !output.IsMachineMode(cmd)
}

// isCompletion は、シェルの補完のためのコマンド（completion・cobra の隠しコマンド __complete など）かを返す。
func isCompletion(root *cobra.Command, args []string) bool {
	if len(args) > 0 && strings.HasPrefix(args[0], "__") {
		return true
	}
	cmd, _, err := root.Find(args)
	if err != nil || cmd == nil {
		return false
	}
	for c := cmd; c != nil; c = c.Parent() {
		if c.Name() == "completion" || strings.HasPrefix(c.Name(), "__") {
			return true
		}
	}
	return false
}
