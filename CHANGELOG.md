# Changelog

## 0.3.2 (2026-12-01)

<!-- Release notes generated using configuration in .github/release.yml at main -->



**Full Changelog**: https://github.com/yasuguin/gmn-cli/compare/gmn-v0.3.1...gmn-v0.3.2

## 0.3.1 (2026-11-30)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
### Features
* feat(gmn): show the Gmn CLI logo above the configure form by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/102


**Full Changelog**: https://github.com/yasuguin/gmn-cli/compare/gmn-v0.3.0...gmn-v0.3.1

## 0.3.0 (2026-11-30)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
### Features
* feat(gmn): read GMN_BACKEND, GMN_PROJECT, and GMN_LOCATION before the shared Google variables by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/71
* feat(gmn): add an optional Buy Me a Coffee link to the root help and package pages by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/72
* feat(gmn): show the optional support link on PyPI, Homebrew, install.sh, and GitHub Releases by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/73
* feat(gmn): add gmn feedback to draft and file issues and show how to open a PR by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/74
* feat(gmn): send questions and ideas to Discussions, label CLI reports, and thank reporters by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/76
* feat(gmn): show what's new once after an upgrade, only to people in a terminal by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/77
* feat(gmn): tell people in a terminal about new versions at most once a day by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/78
* feat(gmn): accept agent-platform as an alias of vertex and read GOOGLE_GENAI_USE_ENTERPRISE by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/81
* feat(gmn): accept enterprise as another alias of vertex by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/82
* feat(gmn): show how to run gmn through npx without installing it by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/83
* feat(gmn): save the Agent Platform backend, project, and location with gmn configure by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/84
* feat(gmn): point people who get stuck on setup to gmn configure for Agent Platform by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/85
* feat(gmn): set the Agent Platform backend, project, and location in the gmn configure form by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/86
* feat(gmn): tell agents and people when the installed gmn-cli skill is out of date by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/89
* feat(gmn): attest release binaries and check installs from npm, PyPI, and Homebrew after publishing by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/98
### Fixes
* fix(gmn): keep the daily update check result and write the notice state safely by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/79
* fix(gmn): hide overlapping secrets longest first in gmn feedback drafts by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/87
* fix(gmn): do not check for updates on dry runs, agent-mode, machine output, feedback, or configure by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/91
* fix(gmn): hide every configured project in gmn feedback drafts, not only the one in use by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/92
* fix(gmn): say in the root help that gmn is an unofficial fork and that support is optional by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/93
* fix(gmn): have agents ask before running gmn through npx, and explain the update check on the package pages by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/94
* fix(gmn): keep notices from printing control characters and skip the update check for help and version by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/96


**Full Changelog**: https://github.com/yasuguin/gmn-cli/compare/gmn-v0.2.0...gmn-v0.3.0

## 0.2.0 (2026-11-27)

<!-- Release notes generated using configuration in .github/release.yml at main -->

## What's Changed
### Features
* feat(plus): show where ADC credentials come from in whoami by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/56
### Fixes
* fix(plus): reject tts --multi-speaker entries with extra '=' separators by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/53
* fix(plus): send requests for the us and eu locations to the multi-region endpoints by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/59
* fix(plus): make music work on Agent Platform by @yasuguin in https://github.com/yasuguin/gmn-cli/pull/60


**Full Changelog**: https://github.com/yasuguin/gmn-cli/compare/gmn-v0.1.2-rc.2...gmn-v0.2.0

## 0.1.2-rc.2 (2026-11-26)

npm の公開を trusted publisher（OIDC）に切り替えたことを確かめるためのプレリリース。利用者向けの変更はない。

**Full Changelog**: https://github.com/yasuguin/gmn-cli/compare/gmn-v0.1.2-rc.1...gmn-v0.1.2-rc.2

## 0.1.2-rc.1 (2026-11-26)

release-please を入れてから最初の公開の流れを確かめるためのプレリリース。利用者向けの変更はない。

**Full Changelog**: https://github.com/yasuguin/gmn-cli/compare/gmn-v0.1.1...gmn-v0.1.2-rc.1

## [0.1.1](https://github.com/yasuguin/gmn-cli/compare/gmn-v0.1.0...gmn-v0.1.1) (2026-11-26)

### 配布

- npm の本体を `@yasuguin/gmn-cli` で公開する。scope なしの `gmn-cli` は、npm が既存のパッケージ名に似すぎるとして公開を拒否したため（`npx @yasuguin/gmn-cli`）。PyPI と Homebrew は `gmn-cli` のまま。

## [0.1.0](https://github.com/yasuguin/gmn-cli/releases/tag/gmn-v0.1.0) (2026-11-26)

google-gemini/gemini-api-cli（本家 v0.5.0）の非公式の fork として、`gmn` を最初に公開した版。旧名 `gemini-headless-cli` から改名した（旧名の版は取り下げ済み。経緯は [ADR 0001](docs/adr/0001-name-without-google-trademarks.md)）。

### Agent Platform（旧 Vertex AI）対応

- `--backend vertex`、または `GOOGLE_GENAI_USE_VERTEXAI=true`・`GOOGLE_CLOUD_PROJECT`・`GOOGLE_CLOUD_LOCATION` で、同じコマンドから Agent Platform を呼べる。既定は本家と同じ Gemini API。
- 認証は Application Default Credentials（ADC）。トークンは要求ごとに更新するので、長い処理でも期限切れで落ちない。
- `generate`・`analyze`・`transcribe`・`agent`・`models list`/`get` が Agent Platform で動く。`image` と `tts` は `generateContent` で動く。
- モデル名は両方で同じ名前を使える。Agent Platform に無い既定のモデルは代わりのモデルに読み替え、`--model` で明示したモデルが無ければ候補を示して止まる。
- `analyze`・`transcribe` の入力に `gs://` の URI を渡せる。
- Agent Platform に無いコマンド（`files upload` など）は、送る前に理由を示して止まる。

### 本家と並べて使う

- コマンド `gmn`・設定の置き場所・キーチェーンのサービス名を本家と分け、本家の `gemini-api` と同時に入れられる。
- `gmn --version` に、土台にした本家の版を出す。

### 配布

- GitHub Releases（6 種類の OS・CPU）、Homebrew（`brew install --cask yasuguin/tap/gmn-cli`）、PyPI（`uvx gmn-cli`）、checksum を確かめる install スクリプト。
- npm は OS 別のパッケージだけが出て、本体は 0.1.1 から（上記）。
- エージェント向けの skill を同梱する。
