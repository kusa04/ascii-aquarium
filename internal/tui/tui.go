package tui

import (
	"github.com/gdamore/tcell/v3"
)

func Tui() {
	screen, err := tcell.NewScreen()
	if err != nil {
		panic(err)
	}
	if err := screen.Init(); err != nil {
		panic(err)
	}

	defer screen.Fini()

	screen.EnableMouse()

	// var str []rune = []rune("Hello, World!")

	// １文字ずつ取り出して表示するやり方
	// for i, r := range str {
	// 	screen.SetContent(i, 0, r, nil, tcell.StyleDefault)
	// }

	screen.PutStrStyled(0, 0, "Hello, World!", tcell.StyleDefault)

	for {
		screen.Show()
		ev := <-screen.EventQ()

		switch ev := ev.(type) {
		case *tcell.EventKey:
			if ev.Key() == tcell.KeyEscape {
				return
			}
		}
	}

}
