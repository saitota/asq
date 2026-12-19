# パッケージの依存方向を import の検査テストで固定する

- 状態: 採用
- 日付: 2026-12-18

## 背景

- 依存方向は DESIGN/README.md と AGENTS.md に書いてあるだけで、破っても `task check` が落ちなかった
- `source` は `session` のほかに `ansitext`（`RGB`）も import している。設計書は `session` への依存としか書いていなかった

## 決定

- `internal/archtest/imports_test.go` の表を依存方向の唯一の定義にし、`go test ./...` で検査する。標準ライブラリの `go/parser` だけを使う
- `source` が `ansitext` を import するのは許す。表と DESIGN/README.md に書く
- 依存方向の検査は `_test.go` を除く。agentsview の smoke test は実物の CLI に対して `source.Resume` を確かめるため `source` を import する。`agentsviewtest` を import できるのはテストだけ、というルールは `_test.go` を対象にする
- `session.Source` による分岐は、`internal/source` の外で `source.Claude` などの定数や登録済みの名前の文字列を `==`・`!=`・`case` に使うことを禁じる形で検査する。型を介した間接的な分岐（変数に入れてから比較する）までは検出できない

## 却下した案

- 外部の lint ツール: 依存が増える。標準ライブラリで足りる
