#!/usr/bin/env bash
# gmn-cli の利用状況（npm・PyPI・Homebrew の DL 数、GitHub の閲覧・clone・参照元、Sponsors）を集めて表示する。
# 読み方（bot と人の見分け方）は .agents/skills/gmn-usage-stats/SKILL.md に書く。
# traffic API は repo への push 権限が要るので、保守者の gh でしか全部は取れない。
set -euo pipefail

owner=yasuguin
repo=gmn-cli
tap=homebrew-tap
npm_pkg=@yasuguin%2Fgmn-cli
pypi_pkg=gmn-cli
since=${1:-$(date -u -v-30d +%F 2>/dev/null || date -u -d '30 days ago' +%F)}
until=$(date -u +%F)

for cmd in gh curl jq; do
	command -v "$cmd" >/dev/null || {
		echo "$cmd が無い。直し方: mise use -g $cmd などで入れる" >&2
		exit 1
	}
done

section() { printf '\n== %s\n' "$1"; }

section "npm（${since} 〜 ${until}）"
curl -fsS "https://api.npmjs.org/downloads/range/$since:$until/$npm_pkg" |
	jq -r '"合計 \([.downloads[].downloads] | add)", (.downloads[] | select(.downloads > 0) | "\(.day) \(.downloads)")'
echo "-- 版ごと（直近 7 日）"
curl -fsS "https://api.npmjs.org/versions/$npm_pkg/last-week" |
	jq -r '.downloads | to_entries[] | "\(.key) \(.value)"'

# pypistats は直近 180 日だけを持つ。カテゴリの合計と日ごとを出す。
pypi_sum() {
	curl -fsS "https://pypistats.org/api/packages/$pypi_pkg/$1" |
		jq -r --arg since "$since" '[.data[] | select(.date >= $since)] | group_by(.category)[] | "\(.[0].category) \([.[].downloads] | add)"'
}
section "PyPI（${since} 〜。uv・pip を含む）"
echo "-- ミラーの有無"
pypi_sum overall
echo "-- OS（null は OS を送らないクライアント）"
pypi_sum system
echo "-- Python の版"
pypi_sum python_minor
echo "-- 日ごと（ミラー抜き）"
curl -fsS "https://pypistats.org/api/packages/$pypi_pkg/overall?mirrors=false" |
	jq -r --arg since "$since" '.data[] | select(.date >= $since) | "\(.date) \(.downloads)"'

section "GitHub Release の asset（Homebrew の cask はここから取る）"
gh api "repos/$owner/$repo/releases" --paginate \
	--jq '.[] | "\(.tag_name) \(.published_at[:10]) " + ([.assets[] | select(.name | test("checksums") | not) | "\(.name | sub("gmn-cli_"; "") | sub("\\.(tar\\.gz|zip)$"; ""))=\(.download_count)"] | join(" "))'

for r in "$repo" "$tap"; do
	section "${r} の traffic（直近 14 日。回数/重複を除いた人数）"
	gh api "repos/$owner/$r/traffic/views" --jq '"閲覧 \(.count)/\(.uniques)"'
	gh api "repos/$owner/$r/traffic/clones" --jq '"clone \(.count)/\(.uniques)", (.clones[] | select(.count > 0) | "  \(.timestamp[:10]) \(.count)/\(.uniques)")'
	echo "-- 参照元"
	gh api "repos/$owner/$r/traffic/popular/referrers" --jq '.[] | "  \(.referrer) \(.count)/\(.uniques)"'
	echo "-- よく見られたページ"
	gh api "repos/$owner/$r/traffic/popular/paths" --jq '.[] | "  \(.path) \(.count)/\(.uniques)"'
done

section "Actions の実行回数（clone の大半はこれ。直近 14 日）"
recent=$(date -u -v-14d +%F 2>/dev/null || date -u -d '14 days ago' +%F)
gh api "repos/$owner/$repo/actions/runs?created=>=$recent&per_page=1" --jq '"\(.total_count) 回"'

section "star・fork・GitHub Sponsors"
gh api "repos/$owner/$repo" --jq '"star \(.stargazers_count) fork \(.forks_count)"'
gh api graphql -f query="{user(login:\"$owner\"){hasSponsorsListing sponsorshipsAsMaintainer(first:1){totalCount}}}" \
	--jq '.data.user | "Sponsors の掲載 \(.hasSponsorsListing) 支援者 \(.sponsorshipsAsMaintainer.totalCount)"'
