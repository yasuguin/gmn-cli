---
name: gmn-usage-stats
description: gmn-cli の利用状況（npm・PyPI（uv・pip）・Homebrew の DL 数、bot と人の内訳、GitHub の閲覧・参照元、Sponsors、Snyk の package health）を調べるときに使う。「DL 数を知りたい」「どれくらい使われてる？」「流入経路は？」「健康スコアは？」で使う。保守者向けで、利用者向けではない。
metadata:
  internal: true
---

# 利用状況の確認（保守者向け）

`metadata.internal: true` で `npx skills add` の一覧から外している。

## 手順

1. `bash scripts/gmn/usage-stats.sh [開始日 YYYY-MM-DD]` を実行する。開始日を省くと直近 30 日。traffic は GitHub の仕様で直近 14 日だけ。
2. 下の基準で bot と人を分け、経路ごとに「表の数」と「人と見られる数」を並べて報告する。推定の数は、何を引いたかを添える。

## bot と人の見分け方

- **npm**: ミラーとスキャナーは公開した版を全部取っていく。誰も入れないはずの版（`0.0.0-stage`、古い rc）の DL 数がその下駄になる。各版の数から下駄を引いた残りが人の分。公開直後の日は特に下駄が大きい。
- **PyPI**: `overall` の `with_mirrors` と `without_mirrors` の差はミラー。さらに、ミラー抜きのうち OS（`system`）が `null` の分は pip・uv 以外のクライアント（スキャナーなど）と見る。pip と uv は OS を送るので、`Darwin`・`Linux`・`Windows` の分が人に近い。
- **Homebrew**: 自前の tap の cask なので Homebrew の analytics には載らない。cask が取りに行く Release の `Darwin_*` asset の数で見る。release の workflow が asset を 1 回ずつ取るので、どの asset にも付く最低の数を引く。
- **GitHub の clone**: ほぼ Actions の checkout。Actions の実行回数と並べて、人の clone とは数えない。
- **GitHub の閲覧**: 人数（uniques）が少ないうちは、保守者本人の閲覧が大半を占める。

自分の動作確認（公開直後に 1 つの OS・1 日に集中する DL）も混ざる。日ごとの数に偏りがあれば、そのことを添える。

## Snyk の package health の読み方

スクリプトは Snyk の PyPI のページの項目と、repo に実際にある community ファイルを並べて出す。

- Contributing.md・Code of Conduct・Funding・LICENSE・Last Commit・Contributors は、Snyk が GitHub から読む項目。repo にファイルがあるのに No・Unknown なら、Snyk がまだ GitHub を取り込んでいない。repo を直しても変わらないので、待つと報告する。
- repo にも無いものだけが、repo を直して上げられる項目。
- Popularity（star・fork・DL）はコードでは上げられない。

## 取れないもの

- npm・PyPI・Homebrew の流入経路。レジストリは参照元を公開していない。分かるのは GitHub の参照元だけ。
- PyPI の installer（uv・pip・bandersnatch など）ごとの内訳は、BigQuery の公開データセット `bigquery-public-data.pypi.file_downloads` の `details.installer.name` で取れる。ただし費用が実行者の GCP project に付くので、実行する前に利用者に確かめる。
