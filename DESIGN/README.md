# 設計

asq は、agentsview が集めたコーディングエージェントのセッションを取得してローカルにキャッシュし、一覧・検索・resume を提供する。決定の経緯は [ADR](../ADR/) にある。

## パッケージ

| パッケージ | 責務 |
|---|---|
| `internal/cli` | サブコマンド、出力（表・TSV・JSON）、ピッカー行とプレビュー、resume。`list --fzf` の行レイアウトは `selection.go` に、`list --json` の出力形は `json.go` にだけ置く |
| `internal/tui` | 対話ピッカー |
| `internal/agentsview` | agentsview からの取得とメッセージキャッシュ。保存形式は `cache.go` にだけ置く |
| `internal/progress` | 同期進捗と警告の stderr 描画 |
| `internal/source` | 表示色（RGB の値。SGR の文字列は持たない）と、resume できるエージェントの登録簿（argv と ID の検証）。`session.Source` で分岐するのはここだけ |
| `internal/session` | 共通モデル、正規化、絞り込み、ID 解決、cwd の一致判定 |
| `internal/ansitext` | ANSI エスケープの除去と、ANSI を含む文字列の幅計算・切り詰め・折り返し・幅揃え。前景色・背景色を付けて reset で閉じる関数（`Paint`・`PaintOn`）もここに置く。エスケープの文法を知るのはここだけ |
| `internal/buildinfo` | バージョン表示 |
| `internal/agentsviewtest` | テスト用の agentsview スタブ。CLI 契約を模すのはここだけ。import できるのはテストだけ |
| `internal/archtest` | 下の依存方向を import の検査で固定するテスト |

内部パッケージを束ねるのは `cli` だけで、`cli` を import するのは `cmd/asq` だけ。`agentsview` は `session` に、`source` は `session` と `ansitext`（`RGB`）に、`tui` は `ansitext` に依存する。`session`・`ansitext`・`progress`・`buildinfo` は内部パッケージに依存せず、`progress` は `agentsview.Reporter` を暗黙に満たす。

この依存方向は `internal/archtest/imports_test.go` の表が唯一の定義で、`go test ./...` が検査する。新しいパッケージは表に足さないとテストが落ちる。依存方向の検査は `_test.go` を除く。`session.Source` の定数（`source.Claude` など）や名前の文字列との比較を `internal/source` の外に書くことも同じテストが禁じる。

## 処理の流れ

1. `cli` が `agentsview.Client.Sessions()` で全セッションを得る
2. `session.Filter` で絞り込み、新しい順に並べる
3. `list` は出力する。`pick` と `resume` はセッションを選び、そのエージェントの CLI をセッションの cwd で起動する

stdout はコマンド出力に使う。進捗と警告は stderr、ピッカーは `/dev/tty` に描く。

## 文書

- [agentsview.md](agentsview.md): 取得、前提、キャッシュ、劣化動作、進捗
- [cli/](cli/): 機能ごとのファイル。項目は名前順に並べ、足すときは末尾でなく名前順の位置に入れる
  - [color.md](cli/color.md): 色
  - [dispatch.md](cli/dispatch.md): 振り分け
  - [fzf-protocol.md](cli/fzf-protocol.md): 選択プロトコル
  - [list.md](cli/list.md): list
  - [picker.md](cli/picker.md): ピッカー
  - [pr-links.md](cli/pr-links.md): PR 連携
  - [resume.md](cli/resume.md): resume
  - [sanitize.md](cli/sanitize.md): 出力の無害化
  - [session-arg.md](cli/session-arg.md): セッション指定
