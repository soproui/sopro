//go:build js && wasm

// Command form is a size probe: the smallest program that uses one family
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
	core.Mount(root, form())
	select {}
}

func form() core.Component {
	f := ui.NewForm()
	name := ui.NewField(f, "name", "", ui.Required[string]("r"), ui.MinLen(3, "m"), ui.Email("e"))
	ok := ui.NewField(f, "ok", false)
	return f.View(func(done func(error)) { done(nil) },
		ui.Input(name).Label("n").Help("h"), ui.TextArea(name).Label("t"),
		ui.Select(name, ui.Option{Value: "a", Label: "A"}).Label("s"),
		ui.RadioGroup(name, ui.Option{Value: "a", Label: "A"}).Label("r"),
		ui.Checkbox(ok).Label("c"), ui.Switch(ok).Label("w"), ui.SubmitButton(f, "go"))
}
