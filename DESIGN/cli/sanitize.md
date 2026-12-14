# CLI: 出力の無害化

- セッション由来の文字列（名前・ブランチ・cwd・スニペット・ID）は、端末と TSV に出す前に `sanitizeDisplay` (`internal/cli/sanitize.go`) で ANSI と制御文字を除く。タブは空白にする。表・`list --verbose`・`list --fzf`・ピッカー・`asq preview` (色なしでも `renderPreview` の中で掛ける) が対象
- エラー文に入れるセッション由来の ID・cwd は `%q` で入れる (`validateSessionCWD`、`source.Resume`)。`os.Stat` のエラーは生のパスを含むので原因 (`PathError.Err`) だけを包む
- `list --json` は生の値のまま出す
- `--fzf` の行に asq 自身が付ける色と conceal のエスケープは除かない
