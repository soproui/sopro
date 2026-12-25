//go:build js && wasm

// Command router is a size probe: the smallest program that uses one family
// of Sopro's API. scripts/measure-sizes.sh builds every probe and reports
// what each family adds to the empty program.
package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/router"
)

func main() {
	root, _ := dom.Query("#app")
	core.Mount(root, router.New(router.Route("/", func(router.Params) core.Component { return html.Div() }), router.Route("/c/:id", func(p router.Params) core.Component { return html.Div(html.Text(p.Get("id") + p.Query("q"))) })).Outlet())
	select {}
}
