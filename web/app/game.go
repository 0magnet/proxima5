//go:build js && wasm

package app

import "github.com/gdamore/tcell/v3"

// play runs the game on a terminal until it is quit.
func play(t *shellTty) error {
	screen, err := tcell.NewTerminfoScreenFromTty(t, tcell.OptTerm("xterm-256color"), tcell.OptColors(1<<24))
	if err != nil {
		return err
	}
	return run(screen, t)
}
