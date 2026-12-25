//go:build js && wasm

// Command depth measures how deeply components can be nested before the
// stack of a callback overflows. TinyGo runs every event callback on a
// goroutine with a fixed stack, and mounting is recursive, so the stack
// size bounds the nesting (docs/adr/0006).
//
// It mounts ?n= nested containers from a timer callback and, when that
// returns, records n in the data-mounted attribute of <html>.
// scripts/measure-depth.sh drives it.
package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/internal/num"
	"github.com/soproui/sopro/router"
	"github.com/soproui/sopro/ui"
)

func nest(n int) ui.Component {
	if n == 0 {
		return ui.Text("leaf")
	}
	return ui.Box(nest(n - 1))
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("depth: #app not found")
	}
	n, _ := num.Atoi(router.QueryValue(dom.Search(), "n"))
	dom.SetTimeout(0, func() {
		core.Mount(root, nest(n))
		dom.Root().SetAttr("data-mounted", router.QueryValue(dom.Search(), "n"))
	})
	select {}
}
