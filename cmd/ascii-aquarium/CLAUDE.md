# cmd/ascii-aquarium/

ターミナル版(TUI)のエントリポイント。水槽を起動し、キー入力を受け、終了時に全 goroutine を止める。

- 現在の `main.go` は `tui.Tui()` を呼んで `Hello, World!` を表示するだけ(Esc で終了)。持ち主がここから実装する
- 実行は `make run`、ビルドは `make build`
