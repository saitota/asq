# AGENTS.md

asq は、agentsview が集めたコーディングエージェントのセッションを一覧・検索・resume する Go 製 CLI。

## コマンド

```sh
task check                                    # ビルド、テスト、vet
go test ./internal/cli -run TestName          # 単体のテスト
ASQ_AGENTSVIEW_SMOKE=1 go test ./internal/agentsview   # 実物の agentsview との契約確認
task demo                                     # demo/demo.gif を録り直す
```

## 構成

- `cmd/asq`: エントリポイント
- `internal/`: パッケージの責務と依存方向は [DESIGN/README.md](DESIGN/README.md) の表に従う
- `DESIGN/`: 現在の仕組み
- `ADR/`: 決定の経緯。新規は `ADR/YYYYMMDD-<slug>.md` (作成日 + 内容) で追加する。既存の連番 ADR (`0001`〜`0008`) はそのまま残し、過去の ADR は書き換えない。ADR へのリンクも新しい名前で書く
- `demo/`: デモ録画用のスタブとダミーセッション

## 規約

- 内部パッケージを束ねるのは `internal/cli` だけ
- `session.Source` による分岐は `internal/source` にだけ置く
- stdout はコマンド出力、進捗と警告は stderr、ピッカーは `/dev/tty`
- agentsview の CLI 契約を模すのは `internal/agentsviewtest` だけ
- 挙動を変えたら `DESIGN/` を、方針を変えたら `ADR/` を同じ PR で更新する
- 一覧・表・case のテーブルに項目を足すときは、末尾でなく名前順の位置に入れる (並行する PR が末尾の同じ行に足して conflict するため)
- `DESIGN/` は機能ごとのファイルに書く。1 つの文書に機能の記述を足し続けない (CLI は `DESIGN/cli/`)
- README は英語、`DESIGN/` と `ADR/` は日本語
- ピッカーの見た目を変えたら `task demo` で GIF を録り直す
