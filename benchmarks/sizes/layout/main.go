//go:build js && wasm

// Command layout is a size probe: the smallest program that uses one family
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
	core.Mount(root, ui.Grid(ui.HBox(ui.Text("a"), ui.Spacer()), ui.VBox(ui.Heading("b"))).Columns(1).MD(ui.Columns(2)).Gap(8))
	select {}
}
