//go:build js && wasm

// Command list is a size probe: the smallest program that uses one family
// of Sopro's API. scripts/measure-sizes.sh builds every probe and reports
// what each family adds to the empty program.
package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

func main() {
	root, _ := dom.Query("#app")
	core.Mount(root, html.Ul(core.For(reactive.NewSignalFunc([]string{"a"}, nil), func(s string) string { return s }, func(s string) core.Component { return html.Li(html.Text(s)) })))
	select {}
}
