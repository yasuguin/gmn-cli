<div align="center">
  <img src="assets/gmn-wordmark.svg" alt="Gmn CLI" width="420">

# Gmn CLI — ターミナルから Gemini API と Agent Platform を使う

[![Release](https://img.shields.io/github/v/release/yasuguin/gmn-cli?style=flat-square)](https://github.com/yasuguin/gmn-cli/releases/latest)
[![License](https://img.shields.io/github/license/yasuguin/gmn-cli?style=flat-square)](../LICENSE)
[![Homebrew](https://img.shields.io/badge/Homebrew-yasuguin%2Ftap-fbb040?style=flat-square&logo=homebrew)](https://github.com/yasuguin/homebrew-tap)

[English](README.md) | **日本語**

</div>

Gmn CLI（コマンドは `gmn`）は、ワンショットのコマンドラインクライアントです。Gemini API または Agent Platform（旧 Vertex AI）経由で、Gemini のモデルを呼びます。エージェント、スクリプト、CI から使う前提で作っていて、リクエストを 1 回送って結果を返します。自分でファイルを編集したりツールを実行したりはせず、対話型の Gemini CLI エージェントでもありません。

```bash
gmn generate "Write a haiku about APIs"
gmn image "A friendly robot mascot" --out ./assets/
gmn transcribe -i meeting.mp3 --format srt --out meeting.srt
```

`gmn` は [google-gemini/gemini-api-cli](https://github.com/google-gemini/gemini-api-cli) の非公式の fork で、Google とは関係ありません。upstream の `gemini-api` コマンドと競合せず併用できます。gmn を使うにはこの README だけで足ります。共通のコマンドの例は [upstream の README](https://github.com/google-gemini/gemini-api-cli#readme) にもっとあります。

gmn は個人が趣味で開発・無償公開しているツールです。気に入っていただけたら、開発継続の励みになりますのでコーヒー一杯分のご支援をいただけると嬉しいです。

<a href="https://www.buymeacoffee.com/yasuguin" target="_blank"><img src="https://cdn.buymeacoffee.com/buttons/default-orange.png" alt="Buy Me A Coffee" height="41" width="174"></a>

## 違い

- Gemini API（デフォルト）: upstream と同じ動作です。
- Agent Platform（旧 Vertex AI）: 同じコマンドから Agent Platform を呼び出せます。認証には Application Default Credentials (ADC) を使います。IAM、監査ログ、VPC Service Controls が必要で、API キーを配布できない場合に使用してください。`aiplatform.googleapis.com` のデータアクセス監査ログはデフォルトで無効です。呼び出しを記録するには、プロジェクトで有効にしてください。有効にすると、Interactions API の呼び出し（`generate`）と `generateContent` の呼び出し（`image`）が記録されます。記録には、呼び出したアカウントが付きます。2026-11-27 に確認しました。設定が効くまで 1〜2 分かかりました。upstream にも同じ[機能要望](https://github.com/google-gemini/gemini-api-cli/issues/241)が出ています。
- 設定ファイルの場所とコマンド名が分かれているため、両方の CLI を同時にインストールできます。

## インストール

どれか 1 つを選んでください。どの方法でも同じ `gmn` のバイナリを使います。

### Homebrew（macOS）

Homebrew は、公式以外の tap の cask を読み込む前に、その tap を信頼するよう求めます。初回だけ tap を信頼してから入れます。

```bash
brew trust yasuguin/tap
brew install --cask yasuguin/tap/gmn-cli
```

### mise

GitHub Releases から入れます。Node.js は要りません。

```bash
mise use -g github:yasuguin/gmn-cli
```

npm から入れます。GitHub への通信が止められたネットワークや、GitHub API の回数の上限に当たる CI で使えます。

```bash
mise use -g npm:@yasuguin/gmn-cli
```

### npm

入れずに実行する:

```bash
npx @yasuguin/gmn-cli --help
```

入れずに Agent Platform を呼ぶ（バックエンドとプロジェクトはフラグで渡す）。`-y` は npx のインストールの確認を飛ばし、`@latest` は呼ぶたびに最新の版を使わせます:

```bash
npx -y @yasuguin/gmn-cli@latest generate "Write a haiku about APIs" --backend vertex --project my-project
```

```bash
pnpm dlx @yasuguin/gmn-cli --help
```

グローバルに入れる:

```bash
pnpm add -g @yasuguin/gmn-cli
```

### PyPI

入れずに実行する:

```bash
uvx gmn-cli --help
```

ツールとして入れる。`gmn` と `gmn-cli` の 2 つのコマンドが使えます。

```bash
uv tool install gmn-cli
```

### インストールスクリプト（macOS・Linux）

```bash
curl -fsSL https://raw.githubusercontent.com/yasuguin/gmn-cli/main/scripts/gmn/install.sh | bash
```

[GitHub Releases](https://github.com/yasuguin/gmn-cli/releases)（タグ `gmn-v*`）からバイナリをダウンロードし、`checksums.txt` と照合します。照合に失敗したら何も入れません。書き込めれば `/usr/local/bin` に、書き込めなければ `~/.local/bin` に入れます。

入れる場所や版を決めるときは、`GMN_INSTALL_DIR` と `GMN_VERSION` を渡します。

```bash
curl -fsSL https://raw.githubusercontent.com/yasuguin/gmn-cli/main/scripts/gmn/install.sh | GMN_INSTALL_DIR="$HOME/bin" GMN_VERSION=0.1.0 bash
```

### Windows

インストールスクリプトは Windows に対応していません。[GitHub Releases](https://github.com/yasuguin/gmn-cli/releases) から zip をダウンロードしてください。

## クイックスタート

### Gemini API

```bash
export GEMINI_API_KEY=...        # or: gmn configure
gmn generate "Write a haiku about APIs"
```

### Agent Platform

```bash
gcloud auth application-default login
export GMN_BACKEND=vertex
export GMN_PROJECT=my-project
export GMN_LOCATION=global
gmn whoami
gmn generate "Write a haiku about APIs"
```

課金が発生する呼び出しの前に `whoami` で確認してください。バックエンド、プロジェクト、ロケーションと、それぞれの参照元が表示されます。

環境変数の代わりに、`gmn configure --backend vertex --project my-project` で一度保存しておくこともできます。端末でフラグを付けずに `gmn configure` を実行すると、フォームで設定できます。

## コマンド

- `generate "<プロンプト>"`: プロンプトから文章を作ります。`-i <ファイル>` でファイルを添え、`--stdin` でプロンプトを標準入力から読み、`--system` でシステム指示を渡します。
- `analyze -i <ファイル> "<質問>"`: PDF・画像・音声・動画・CSV やテキスト・YouTube の URL について質問します。
- `transcribe -i <ファイル> --format md|text|json|srt`: 音声や動画を文字に起こします。
- `image "<プロンプト>" --out <パス>`: 画像を作ります。`-i <画像>` を足すと、その画像を直します。
- `tts "<文章>" --out <ファイル>.wav`: 音声を作ります。`--voice` で声を選び、`--multi-speaker "A=Kore,B=Puck"` で対話を読み上げます。
- `music`・`video`: 音楽と動画を作ります。
- `agent run`・`agent status`・`agent cancel`: モデルやマネージドエージェントを、バックグラウンドも含めて動かします。
- `models`・`models list`: モデルの一覧と、手元の認証情報で使えるモデルを出します。
- `files upload`: 大きなファイルを上げます（Gemini API だけ。Agent Platform では `gs://` の URI を `-i` に渡します）。
- `configure`・`whoami`: 設定を保存し、使われるバックエンド・プロジェクト・認証情報を表示します。
- `feedback`: この fork への不具合の報告や質問の下書きを作ります。

フラグと例は `gmn <コマンド> --help` ですべて見られます。

## スクリプトとエージェント向けのフラグ

- `--timeout 3m`: スクリプトやエージェントからは必ず付けてください。既定では期限が無く、応答が来ないと待ち続けます。
- `--dry-run`: 送らずにリクエストを表示します。認証情報は伏せます。
- `-o json`・`--jq '<式>'`: 機械が読む形で出力します。
- `--no-interactive`: 質問やフォームを出しません。
- `--agent-mode`: エラーを直し方付きの構造化した形で stderr に出します。
- 終了コード: `0` 成功、`1` 実行時のエラー、`2` 使い方の誤り（Agent Platform に無いコマンドを含む）、`3` 認証・認可のエラー。

`gmn --help-global` で、全体のフラグ（認証・通信・出力）をすべて見られます。

## エージェントから使う

コーディングエージェントに `gmn` の呼び方を教える agent skill（[skills/gmn-cli](../skills/gmn-cli/SKILL.md)）を同梱しています。[skills](https://github.com/vercel-labs/skills) CLI で入れられます。

```bash
npx skills add yasuguin/gmn-cli
```

## Agent Platform の設定

各設定は以下の順序で読み込まれ、最初に設定されていたものが優先されます。

1. フラグ: `--backend vertex`（`agent-platform`・`enterprise` も可）, `--project`, `--location`
2. 環境変数: `GMN_BACKEND`, `GMN_PROJECT`, `GMN_LOCATION`。無ければ共有の名前を使います。`GOOGLE_GENAI_USE_ENTERPRISE`, `GOOGLE_GENAI_USE_VERTEXAI`, `GOOGLE_CLOUD_PROJECT`, `GOOGLE_CLOUD_LOCATION`
3. 設定ファイル: `~/.config/gmn/config.yaml`
4. デフォルト: `gemini` バックエンド、ロケーション `global`

```yaml
backend: vertex
project: my-project
location: global
```

設定ファイルを手で書かずに、同じフラグを `configure` に渡しても保存できます。空の値か `--clear backend,project,location` で消せます。端末でフラグを付けずに `gmn configure` を実行すると、フォームで設定できます。

```bash
gmn configure --backend vertex --project my-project
```

`--backend vertex` 指定時の認証順序は以下のとおりです。

1. `--access-token`（指定されている場合）
2. ADC: `GOOGLE_APPLICATION_CREDENTIALS`、gcloud の ADC ファイル、またはメタデータサーバー（Cloud Run、GCE、Workload Identity）

サービスアカウントとして実行する場合は、次のどちらかを使います。

- 鍵ファイル: `export GOOGLE_APPLICATION_CREDENTIALS=/path/to/sa-key.json`
- 鍵を作らずになりすます: `gcloud auth application-default login --impersonate-service-account=SA_EMAIL`

サービスアカウントには、プロジェクトの `roles/aiplatform.user` が必要です。

トークンはリクエストごとに更新されるため、長時間の実行（動画のポーリングやエージェントの長時間実行など）でも期限切れで失敗しません。クォータプロジェクトには、`--user-project` を指定しない限り `--project` の値が使われます。

API キーは Agent Platform には送信されません。

環境変数:

| 変数 | 既定値 | 説明 |
| --- | --- | --- |
| `GEMINI_API_KEY` | なし | Gemini API の API キー。Agent Platform には送信されません。 |
| `GMN_BACKEND` | `gemini` | `vertex`（`agent-platform`・`enterprise` も可）で Agent Platform、`gemini` で Gemini API を使います。gmn だけが読みます。 |
| `GMN_PROJECT` | なし | Agent Platform で使う Google Cloud のプロジェクト。gmn だけが読みます。 |
| `GMN_LOCATION` | `global` | Agent Platform のロケーション。gmn だけが読みます。 |
| `GOOGLE_GENAI_USE_ENTERPRISE` | `false` | `GMN_BACKEND` が無いときに使います。`true` か `1` で Agent Platform。Google Gen AI SDK が `GOOGLE_GENAI_USE_VERTEXAI` の後継として足した名前で、SDK と同じく `GOOGLE_GENAI_USE_VERTEXAI` より優先します。これで接続先が決まったときは stderr に Hint を出します。 |
| `GOOGLE_GENAI_USE_VERTEXAI` | `false` | `GMN_BACKEND` と `GOOGLE_GENAI_USE_ENTERPRISE` が無いときに使います。`true` か `1` で Agent Platform。Google Gen AI SDK も読むので、これで接続先が決まったときは stderr に Hint を出します。 |
| `GOOGLE_CLOUD_PROJECT` | なし | `GMN_PROJECT` が無いときに使います。 |
| `GOOGLE_CLOUD_LOCATION` | `global` | `GMN_LOCATION` が無いときに使います。 |
| `GOOGLE_APPLICATION_CREDENTIALS` | なし | ADC の認証情報ファイル。gcloud の ADC ファイルより優先されます。 |

## Agent Platform でのコマンド対応状況

特に断りがなければ、2026-11-26 と 2026-11-27 に `global` ロケーションへ実際に送って確かめた結果です。

- 動作するもの:
  - `generate`, `analyze`, `agent run`, `agent status`, `agent list`
  - `transcribe`（デフォルトモデルは置き換えられます。後述）
  - `generateContent` 経由の `image` は、アスペクト比、サイズ、出力 MIME タイプ、画像編集が動作します。対応 4 モデル: `gemini-nano-banana-2.1`・`gemini-3.1-flash-image`・`gemini-3-pro-image`・`gemini-2.5-flash-image`。
    <!-- textlint-allow sentence-length: 対応モデルの名前の列挙。分けると 4 モデルの一覧が読み取れなくなるため -->
  - `generateContent` 経由の `tts` は、`--voice`、`--style`、`--multi-speaker`（最大 2 話者）が動作します。対応 4 モデル: `gemini-3.8-flash-tts`, `gemini-3.8-flash-lite-tts`, `gemini-3.1-flash-tts-preview`, `gemini-2.5-flash-preview-tts`。
  - `music`（`lyria-3-pro-preview` と `lyria-3-clip-preview`）。デフォルトの `lyria-3.5` は Agent Platform で提供されていないため、`lyria-3-pro-preview` に置き換えられます。MP3 ファイルを書き出します。
  - `video`（デフォルトの `gemini-omni-1.2-flash`）
  - `agent cancel`, `agent delete-interaction`, `agent get`, `agent delete`。`agent create` は API に届きますが、ベースエージェント `antigravity-preview-09-2026` は Agent Platform に拒否されます。
  - `models list`, `models get`
  - `analyze` と `transcribe` のローカルファイルは、サイズが小さければインラインで送信されます。大きいメディアは `gs://` URI 経由で扱い、`analyze` と `transcribe` で動作します。
- 送信前に停止するもの（終了コード 2）:
  - `files` および `files upload`: `--input` に `gs://` URI を指定してください
  - `environments`, `triggers`, `webhooks`, `voices`, `credentials`
  - `tts --voice-prompt`（カスタム音声）

ロケーション:

- Interactions API を使うコマンド（上のうち `image`、`tts`、`models` 以外）は、`global`、`us`、`eu` を受け付けます（`generate` で確認）。`us-central1` のような単一リージョンは Agent Platform に拒否されます。
- `image` と `tts` は指定したロケーションに送りますが、モデルごとに提供されるロケーションが限られます。たとえば `us` では、`tts` は動作し、`image` のデフォルトモデルは見つかりません。

## モデル名

- 両方のバックエンドで同じモデル名を使用します。
- `--model` 未指定時、デフォルトモデルが Agent Platform で提供されていない場合は別モデルに置き換えられます。その旨は標準エラー出力（stderr）に表示されます（`-o json` と `--agent-mode` では表示されません）。たとえば `transcribe` では `gemini-3.5-transcribe` の代わりに `gemini-3.8-flash` が使われます。
- Agent Platform で提供されていないモデルを `--model` で明示的に指定した場合、コマンドは停止し、代替モデルの一覧を表示します。コストや品質の変化に気づけるよう、暗黙的なモデルの切り替えは行いません。
  <!-- textlint-allow sentence-length: 動作確認済みモデルの名前の列挙。分けると確認した範囲が読み取れなくなるため -->
- Agent Platform で動作確認済み（2026-11-26）: `gemini-4-hydrogen`（デフォルト）, `gemini-4-argon`, `gemini-4-carbon`, `gemini-4-neon`。`gemini-3.8-flash`, `gemini-3.7-flash`, `gemini-3.5-flash` も同じ日に確認しました。
- 未提供: `gemini-2.5-flash`, `gemini-2.5-pro`, `gemini-flash-latest`, `gemini-pro-latest`, `gemma-4-31b-it`
- `gmn models` で、各モデルの Agent Platform 対応状況を含むオフラインカタログを一覧表示できます。

## upstream との共存

- コマンド: 本ツールは `gmn`、upstream は `gemini-api` です。
- 設定ファイル: 本ツールは `~/.config/gmn/config.yaml`、upstream は `~/.config/gemini-api/config.yaml` です。
- キーチェーンのサービス名も異なります。
- `GEMINI_` プレフィックスの環境変数（`GEMINI_API_KEY` など）は両方で共有されます。

## upstream への追従

本 fork は upstream のリリースだけを取り込み、upstream の `main` にある未リリースの変更は取り込みません。fork のバージョン番号は upstream とは独立しています。`gmn --version` で、ベースにした upstream のリリースも確認できます。

## 問い合わせ

- 不具合と要望: この fork の [Issues](https://github.com/yasuguin/gmn-cli/issues)。fork の問題を upstream に報告しないでください。ターミナルや AI エージェントからは `gmn feedback bug --title "..."` で環境を書き込んだ下書きを作れて、`--submit` で `gh` から起票できます。質問とアイデアは [Discussions](https://github.com/yasuguin/gmn-cli/discussions) へ（`gmn feedback question|idea`）。PR の出し方は `gmn feedback pr` で表示されます。
- 変更履歴: [CHANGELOG](../CHANGELOG.md)
- セキュリティ: [SECURITY.md](SECURITY.md)
- 開発への参加: [CONTRIBUTING.md](CONTRIBUTING.md)

## お知らせ

ターミナルで人が gmn を使うときだけ、新しい版について stderr でお知らせします。

- 更新後の最初の実行で、変更点へのリンクを 1 行出します。
- 1 日 1 回まで、コマンドの実行と並行して GitHub（`api.github.com/repos/yasuguin/gmn-cli/releases/latest`）に最新版を問い合わせます。送るのは User-Agent の gmn の版だけです。新しい版があれば、入れた方法に合う更新コマンドを 1 日 1 回まで出します。

AI エージェントの中・CI・stderr が端末でないとき、何も出さず、何も送りません。また `--dry-run`・`--agent-mode`・`-o json`/`--jq`・`--help`・`--version`・`gmn whoami`・`gmn feedback`・`gmn configure` も同じです。stdout には書きません。必要な記録は `~/.config/gmn/state.json` に置きます。`GMN_NO_UPDATE_NOTIFIER=1` で両方止められます。

<!-- textlint-allow sentence-length: 見る場所の列挙。分けると skill の置き場所の一覧が読み取れなくなるため -->
agent skill は、gmn を更新しても入れた時点の写しのまま残ります。1 日 1 回まで、gmn はよく使われる skill の置き場所（`~/.agents/skills`・`~/.claude/skills`・`~/.codex/skills`・`$CLAUDE_CONFIG_DIR/skills`・`$CODEX_HOME/skills`、と今いるディレクトリの同じ場所）にある `gmn-cli/SKILL.md` を見ます。この gmn より古ければ、更新のコマンド（`npx skills update gmn-cli -g` など）を stderr に 1 行出します。上のお知らせと違い、skill を読むのはエージェントなので、AI エージェントの中でも出します。読むのは手元のファイルだけで、何も送りません。CI と `GMN_NO_UPDATE_NOTIFIER=1` のときは出しません。

## 支援

gmn が役に立ったら、[Buy Me a Coffee](https://buymeacoffee.com/yasuguin) から保守を支援できます。任意で、支援の有無で機能は変わりません。

## ライセンス

upstream と同じく Apache-2.0 です。[LICENSE](../LICENSE) を参照してください。本 fork で変更されたファイルには `gmn:` コメントが付いています。
