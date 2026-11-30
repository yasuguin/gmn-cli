# 脆弱性の報告

gmn-cli（google-gemini/gemini-api-cli の非公式の fork）の脆弱性は、公開の Issues ではなく、GitHub の非公開の報告で知らせてください。

- 報告先: [Report a vulnerability](https://github.com/yasuguin/gmn-cli/security/advisories/new)
- 対象: 最新の正式版（npm の `@yasuguin/gmn-cli`、PyPI、Homebrew、GitHub Release）。古い版やプレリリースは直しません。
- 本家にもある問題なら、本家の報告先にも知らせてください。
- API key などの認証情報は、報告に含めないでください。

保守者は 1 人なので、返事は数日かかることがあります。直したら修正版を出し、GitHub Security Advisory で公開します。

## 配布物の確かめ方

GitHub Release の tar.gz・zip・`checksums.txt` には、リリースの workflow で作ったことを示す来歴証明（build provenance attestation）を付けています（0.3.0 から）。

```bash
gh attestation verify gmn-cli_Darwin_arm64.tar.gz --repo yasuguin/gmn-cli
```

npm のパッケージは npm の provenance で、PyPI の wheel は trusted publishing の attestation で、公開した workflow を確かめられます。公開した版の中身は差し替えません（immutable releases）。不具合は新しい版で直します。
