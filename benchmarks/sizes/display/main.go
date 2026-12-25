//go:build js && wasm

// Command display is a size probe: the smallest program that uses one family
// of Sopro's API. scripts/measure-sizes.sh builds every probe and reports
// what each family adds to the empty program.
package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/ui"
)

func main() {
	root, _ := dom.Query("#app")
	core.Mount(root, ui.Card(ui.Badge("a"), ui.Avatar("Ana Lima"), ui.Alert(ui.Info, ui.Text("b")), ui.Spinner("c"), ui.Divider()))
	select {}
}
