#!/usr/bin/env bash
# feedback-label.sh の振る舞いテスト。issue の題と本文から、付けるラベルが決まることを確かめる。
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
pass=0
fail=0
marker=$'text\n\n---\nEnvironment (added by `gmn feedback`):\n- gmn: 0.3.0'

check() {
  local title=$1 body=$2 want=$3 got
  got=$(bash "$here/feedback-label.sh" "$title" "$body" | tr '\n' ',' | sed 's/,$//')
  if [[ "$got" == "$want" ]]; then
    pass=$((pass + 1)); echo "ok   - '${title}' -> '${want}'"
  else
    fail=$((fail + 1)); echo "FAIL - '${title}' -> got '${got}', want '${want}'"
  fi
}

check "bug: generate crashes" "$marker" "from-cli,bug"
check "feature: add --seed" "$marker" "from-cli,enhancement"
check "bug: 手で書いた報告" "no marker" "bug"
check "feature: 手で書いた要望" "no marker" "enhancement"
check "ふつうの題" "$marker" "from-cli"
check "ふつうの題" "no marker" ""
# 本文の途中に引用された印は数えない（行頭の印だけ）
check "質問" "see \`Environment (added by \`gmn feedback\`):\` in docs" ""

echo "pass=${pass} fail=${fail}"
[[ $fail -eq 0 ]]
