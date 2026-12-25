//go:build js && wasm

// Command dialog is a size probe: the smallest program that uses one family
// of Sopro's API. scripts/measure-sizes.sh builds every probe and reports
// what each family adds to the empty program.
package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func main() {
	root, _ := dom.Query("#app")
	core.Mount(root, ui.Dialog(reactive.NewSignal(false), "t", ui.Text("b")))
	select {}
}
