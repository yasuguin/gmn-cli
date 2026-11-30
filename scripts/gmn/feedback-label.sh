#!/usr/bin/env bash
# issue の題と本文から、付けるラベルを 1 行に 1 つ出す（無ければ何も出さない）。
# gmn feedback（CLI・URL のどちらから起票しても）が本文の末尾に足す環境の欄を目印にする。
# 外部の人の起票ではラベルを付けられないので、workflow（gmn-feedback-label）がこの結果で付ける。
#
#   本文の行頭に「Environment (added by `gmn feedback`):」 -> from-cli
#   題が「bug: 」で始まる                                    -> bug
#   題が「feature: 」で始まる                                -> enhancement
#
# 使い方: scripts/gmn/feedback-label.sh "<題>" "<本文>"
set -euo pipefail

if [[ $# -ne 2 ]]; then
  echo "使い方: $0 \"<題>\" \"<本文>\"" >&2
  exit 2
fi
title=$1
body=$2

if printf '%s\n' "$body" | grep -q '^Environment (added by `gmn feedback`):'; then
  echo "from-cli"
fi
case "$title" in
  "bug: "*) echo "bug" ;;
  "feature: "*) echo "enhancement" ;;
esac
