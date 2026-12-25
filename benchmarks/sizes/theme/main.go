//go:build js && wasm

// Command theme is a size probe: the smallest program that uses one family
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
	core.Mount(root, ui.Box(ui.Text("x")).Theme(ui.NewTheme().Primary("#123456").BorderRadius(4).Density(ui.Compact)))
	select {}
}
