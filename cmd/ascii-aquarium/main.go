// Command ascii-aquarium は、アスキーアートの魚が泳ぎ回る水槽をターミナルに表示する。
package main

import (
	"fmt"

	"github.com/kusa04/ascii-aquarium/internal/tui"
)

func main() {
	fmt.Println("ascii-aquarium: 環境構築の確認用。ここから実装を始める")

	fmt.Println("opening TUI...")
	tui.Tui()
	fmt.Println("closed TUI...")
}
