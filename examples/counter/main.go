//go:build js && wasm

// Command counter is the M0 proof of concept, kept as the low-level size
// baseline: it uses only the dom and reactive packages, with no component
// layer. A signal patches the counter text, and a mount/unmount toggle
// proves that listeners and subscriptions are released.
package main

import (
	"strconv"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

func el(tag, testID, text string) dom.Node {
	n := dom.El(tag)
	if testID != "" {
		n.SetAttr("data-testid", testID)
	}
	if text != "" {
		n.SetText(text)
	}
	return n
}

// counter builds one counter instance. Everything it registers belongs to sc.
func counter(sc *reactive.Scope) dom.Node {
	count := reactive.NewSignal(0)

	value := el("output", "count", "")
	reactive.NewEffect(sc, func() {
		value.SetText(strconv.Itoa(count.Get()))
	}, count)

	increment := el("button", "increment", "Increment")
	increment.SetAttr("type", "button")
	sc.OnCleanup(increment.On("click", func(dom.Event) {
		count.Set(count.Get() + 1)
	}))

	p := dom.El("p")
	p.AppendChild(value)
	p.AppendChild(dom.TextNode(" "))
	p.AppendChild(increment)
	return p
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("counter: #app not found")
	}

	host := dom.El("div")
	toggle := el("button", "toggle", "")
	toggle.SetAttr("type", "button")
	diag := el("output", "diag", "")

	var (
		sc   *reactive.Scope
		view dom.Node
	)
	refresh := func() {
		if sc == nil {
			toggle.SetText("Mount")
		} else {
			toggle.SetText("Unmount")
		}
		diag.SetText("callbacks=" + strconv.Itoa(dom.LiveCallbacks()))
	}
	toggle.On("click", func(dom.Event) {
		if sc == nil {
			sc = reactive.NewScope()
			view = counter(sc)
			host.AppendChild(view)
		} else {
			sc.Dispose()
			view.Remove()
			sc = nil
		}
		refresh()
	})

	sc = reactive.NewScope()
	view = counter(sc)
	host.AppendChild(view)
	refresh()

	controls := dom.El("p")
	controls.AppendChild(toggle)
	controls.AppendChild(dom.TextNode(" "))
	controls.AppendChild(diag)
	root.AppendChild(el("h1", "", "Sopro"))
	root.AppendChild(host)
	root.AppendChild(controls)

	select {} // keep the program alive to receive events
}
