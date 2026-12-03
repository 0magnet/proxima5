//go:build js && wasm

// Command term is the Proxima 5 page: a shell in the browser that opens into the game.
package main

import (
	"syscall/js"

	"github.com/0magnet/afero"

	"github.com/0magnet/websh/shell"
	"github.com/0magnet/websh/shell/browser"
	"github.com/0magnet/websh/web"

	"github.com/0magnet/proxima5/web/app"
)

func main() {
	container := js.Global().Get("document").Call("getElementById", "terminal")

	vfs := afero.NewMemMapFs()
	if err := shell.Seed(vfs); err != nil {
		js.Global().Get("console").Call("error", "seed filesystem: "+err.Error())
	}
	browser.Register()
	app.Register()

	sess, err := web.NewSession(container, web.Options{
		FS:       vfs,
		Host:     "you@proxima5",
		Greeting: "Escape from Proxima 5 by Garrett D'Amore (Apache 2.0). Type proxima5 to play again.\r\n",
	})
	if err != nil {
		js.Global().Get("console").Call("error", "proxima5 term: "+err.Error())
		return
	}
	sess.Submit("proxima5")
	select {}
}
