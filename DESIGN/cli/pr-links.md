# CLI: PR 連携

agentsview が `pr_links` として持つ、セッションに連携した PR を検索対象にする。連携ごとに `owner/repo#N`、`pull/N`、URL を足すので、`#N`・`pull/N`・`repo#N` のどれでも当たる。ツールの出力からは番号を拾わない（`gh pr list` の一覧のような関係の薄い番号まで当たるため）。連携の無いセッションの検索語は変わらない。

`list --json` は、連携があるセッションに `pr_links`（`url`・`host`・`repository`・`number` の配列）を出す。連携が無ければキーを出さない。
