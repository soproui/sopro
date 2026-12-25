//go:build js && wasm

// Command app is the benchmark subject: a keyed list of rows driven by the
// buttons below, which cmd/sopro's bench driver clicks and times. The same
// source is built with TinyGo and with the standard Go compiler.
//
// It uses core, html and reactive directly, so it measures the engine and
// not the cost of a particular widget.
package main

import (
	"runtime"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// row is one line of the list. The label is a signal, so changing it
// touches one text node and nothing else.
type row struct {
	id    int
	label *reactive.Signal[string]
}

var (
	rows   = reactive.NewSignalFunc[[]row](nil, nil)
	nextID = 1
	shown  = reactive.NewSignal(false) // the subtree of the mount-cycle scenario
	probe  = reactive.NewSignal("")
)

var words = []string{"amber", "birch", "cedar", "delta", "ember", "fjord", "grove", "harbor"}

func build(n int) []row {
	out := make([]row, n)
	for i := range out {
		out[i] = row{nextID, reactive.NewSignal(words[nextID%len(words)] + " " + strconv.Itoa(nextID))}
		nextID++
	}
	return out
}

func button(id string, fn func()) core.Component {
	return html.Button(html.Text(id)).Attr("type", "button").Attr("data-testid", id).OnClick(fn)
}

func renderRow(r row) core.Component {
	return html.Tr(
		html.Td(html.Text(strconv.Itoa(r.id))),
		html.Td(html.TextOf(r.label)).Class("label"),
		html.Td(html.Button(html.Text("x")).Attr("type", "button").OnClick(func() {
			rows.Set(remove(rows.Get(), r.id))
		})),
	)
}

func remove(list []row, id int) []row {
	out := make([]row, 0, len(list))
	for _, r := range list {
		if r.id != id {
			out = append(out, r)
		}
	}
	return out
}

func main() {
	root, ok := dom.Query("#app")
	if !ok {
		panic("bench: #app not found")
	}
	small := reactive.NewSignalFunc(build(100), nil)

	core.Mount(root, html.Div(
		html.Div(
			button("create", func() { rows.Set(build(1000)) }),
			button("append", func() { rows.Set(append(append([]row(nil), rows.Get()...), build(1000)...)) }),
			button("update-one", func() {
				if list := rows.Get(); len(list) > 0 {
					r := list[len(list)/2]
					r.label.Set(r.label.Get() + "!")
				}
			}),
			button("update-tenth", func() {
				reactive.Batch(func() {
					for i, r := range rows.Get() {
						if i%10 == 0 {
							r.label.Set(r.label.Get() + "!")
						}
					}
				})
			}),
			button("swap", func() {
				list := append([]row(nil), rows.Get()...)
				if len(list) > 998 {
					list[1], list[998] = list[998], list[1]
					rows.Set(list)
				}
			}),
			button("remove", func() {
				if list := rows.Get(); len(list) > 0 {
					rows.Set(remove(list, list[len(list)/2].id))
				}
			}),
			button("clear", func() { rows.Set(nil) }),
			button("toggle", func() { shown.Set(!shown.Get()) }),
			// Reports what is alive: listeners, and memory obtained from
			// the system by the Go runtime.
			button("probe", func() {
				var m runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&m)
				probe.Set("callbacks=" + strconv.Itoa(dom.LiveCallbacks()) +
					" sys=" + strconv.FormatUint(m.Sys, 10) +
					" heap=" + strconv.FormatUint(m.HeapInuse, 10))
			}),
			html.Output(html.TextOf(probe)).Attr("data-testid", "probe-out"),
		).Attr("data-testid", "controls"),
		html.Table(html.Tbody(
			core.For(rows, func(r row) int { return r.id }, renderRow),
		).Attr("data-testid", "rows")),
		core.If(shown, html.Table(html.Tbody(
			core.For(small, func(r row) int { return r.id }, renderRow),
		).Attr("data-testid", "cycle")), nil),
	))
	select {}
}
