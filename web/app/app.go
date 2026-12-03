//go:build js && wasm

// Package app is Escape from Proxima 5 as a websh applet.
package app

import (
	"context"
	"fmt"

	"mvdan.cc/sh/v3/interp"

	"github.com/0magnet/websh/shell"
	"github.com/0magnet/websh/web"
)

const minCols, minRows = 80, 24

// Register adds the proxima5 command to the shell.
func Register() {
	shell.RegisterApplet("proxima5", "Escape from Proxima 5, a terminal space shooter by Garrett D'Amore",
		func(_ context.Context, sh *shell.Shell, hc *interp.HandlerContext, _ []string) int {
			sess := web.SessionFor(sh)
			if sess == nil {
				fmt.Fprintln(hc.Stderr, "proxima5: no terminal here")
				return 1
			}
			t := &shellTty{in: hc.Stdin, out: hc.Stdout, sess: sess, wake: sh.WakeStdin}
			if size, _ := t.WindowSize(); size.Width < minCols || size.Height < minRows {
				fmt.Fprintf(hc.Stderr, "proxima5 needs a terminal of at least %dx%d and this one is %dx%d. Make the window bigger or press F11, then run proxima5 again.\n",
					minCols, minRows, size.Width, size.Height)
				return 1
			}
			if sh.RawMode != nil {
				sh.RawMode(true)
				defer sh.RawMode(false)
			}
			if term := sess.Term; term != nil {
				prev := term.OnResize
				term.OnResize = func(cols, rows int) {
					if prev != nil {
						prev(cols, rows)
					}
					t.tellResize()
				}
				defer func() { term.OnResize = prev }()
			}
			if err := play(t); err != nil {
				fmt.Fprintln(hc.Stderr, "proxima5:", err)
				return 1
			}
			fmt.Fprintln(hc.Stdout, "Escape from Proxima 5, copyright 2015 Garrett D'Amore, Apache 2.0.")
			fmt.Fprintln(hc.Stdout, "Thanks for playing. Type proxima5 to play again.")
			return 0
		})
}
