# gmn-cli

Unofficial fork of google-gemini/gemini-api-cli. Not affiliated with Google.

`gmn` is the fork's CLI. It is installed side by side with the official `gemini-api` command and does not replace it.

## Usage

```sh
uvx gmn-cli --version
uv tool install gmn-cli
uvx --from gmn-cli gmn --version
```

Call Agent Platform (formerly Vertex AI) without installing and without an API key, using your gcloud sign-in (Application Default Credentials):

```sh
gcloud auth application-default login
uvx gmn-cli generate "Hello" --backend vertex --project my-project
```

To skip the flags on later calls, save them once with `uvx gmn-cli configure --backend vertex --project my-project`.

Each OS and CPU architecture gets its own wheel that contains the native binary, so no Go toolchain or Python runtime dependency is needed beyond Python itself.

Source and issues: https://github.com/yasuguin/gmn-cli

Support (optional): https://buymeacoffee.com/yasuguin

## 日本語

google-gemini/gemini-api-cli の非公式の fork です。Google とは関係ありません。

`gmn` がこの fork の CLI です。公式の `gemini-api` コマンドとは別に入り、置き換えません。

使い方は上の Usage のとおりです。インストールせず、API key の代わりに gcloud の認証（ADC）で Agent Platform（旧 Vertex AI）を呼ぶ例も載せています。OS と CPU ごとにネイティブのバイナリ入りの wheel があるので、Python のほかに Go のツールチェーンや Python の依存は要りません。

ソースと Issues: https://github.com/yasuguin/gmn-cli

支援（任意）: https://buymeacoffee.com/yasuguin
