//go:build js && wasm

// Command table is a size probe: the smallest program that uses one family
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
	core.Mount(root, ui.VBox(ui.Table(reactive.NewSignalFunc([]int{1}, nil), func(i int) int { return i }, ui.Column[int]{Title: "n", Sort: "n", Cell: func(int) ui.Component { return ui.Text("x") }}).Sort(reactive.NewSignal(ui.SortBy{})), ui.Pagination(reactive.NewSignal(1), reactive.NewSignal(3))))
	select {}
}
