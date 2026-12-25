//go:build js && wasm

// Command hello is the smallest application written against the component
// API: the counter from the specification. Its size is the fixed cost of the
// framework for the "hello + counter" budget.
package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func Counter() ui.Component {
	count := reactive.NewSignal(0)
	return ui.HBox(
		ui.TextValue(count).Attr("data-testid", "count"),
		ui.Button("Increment").Attr("data-testid", "increment").OnClick(func() {
			count.Set(count.Get() + 1)
		}),
	).Gap(8)
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("hello: #app not found")
	}
	core.Mount(root, Counter())
	select {} // keep the program alive to receive events
}
