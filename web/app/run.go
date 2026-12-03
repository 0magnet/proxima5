package app

import (
	"io"

	"github.com/gdamore/tcell/v3"

	game "github.com/0magnet/proxima5"
)

// The game draws black as palette color 0, which a real terminal shows as
// black and xterm-go shows as its theme's black, a dark gray. Cells the game
// never draws stay the default background, which is black, so the dark gray
// spread over the cavern wherever the game painted. The palette entry is set
// to black for the length of the game and put back after.
const (
	paletteBlack   = "\x1b]4;0;rgb:00/00/00\x1b\\"
	paletteRestore = "\x1b]104;0\x1b\\"
)

// run plays the game on a screen it initializes and finishes. Escape sequences
// that are not the screen's go to tty.
func run(screen tcell.Screen, tty io.Writer) error {
	if _, err := io.WriteString(tty, paletteBlack); err != nil {
		return err
	}
	defer io.WriteString(tty, paletteRestore) //nolint:errcheck // the terminal is the only place to report to
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()
	g := game.NewGame(screen)
	if err := g.Init(); err != nil {
		return err
	}
	return g.Run()
}
