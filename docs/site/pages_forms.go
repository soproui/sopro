//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

type orderItem struct {
	Product *ui.Field[string]
	Qty     *ui.Field[int]
}

// formEngineSections shows what a form does beyond one field and one
// request: checks that take time, rules between fields, rows that repeat
// and leaving with changes not saved.
func formEngineSections() []ui.Component {
	// ---- A check that takes time ----
	account := ui.NewForm()
	user := ui.NewField(account, "user", "", ui.Required[string]("Choose a user name"), ui.MinLen(3, "Use at least 3 characters")).
		CheckAsync(300, func(v string, done func(string)) (cancel func()) {
			// The server of this page is a timer: "ana" and "admin" are taken.
			return dom.SetTimeout(600, func() {
				if v == "ana" || v == "admin" {
					done("This name is taken")
				} else {
					done("")
				}
			})
		})
	password := ui.NewField(account, "password", "", ui.Required[string]("Enter a password"), ui.MinLen(8, "Use at least 8 characters"))
	confirm := ui.NewField(account, "confirm", "", ui.Required[string]("Repeat the password"))
	confirm.Rule(func() string {
		if confirm.Get() != password.Get() {
			return "The passwords are different"
		}
		return ""
	}, password)
	created := reactive.NewSignal("")

	// ---- Rows that repeat ----
	order := ui.NewForm()
	items := ui.NewFieldList(order, "items", func() orderItem {
		return orderItem{
			Product: ui.NewField(order, "product", "", ui.Required[string]("Name the product")),
			Qty:     ui.NewField(order, "qty", 1),
		}
	}).Min(1, "Add at least one item")
	items.Init(1, nil)
	saved := reactive.NewSignal("")
	state := reactive.NewComputed(nil, func() string {
		if order.Dirty().Get() {
			return "There are changes not saved."
		}
		return "Nothing to save."
	}, order.Dirty())

	return []ui.Component{
		section("Checks that take time, rules between fields",
			example(
				html.Div(account.View(func(done func(error)) {
					created.Set("Account " + user.Get() + " created")
					done(nil)
				},
					ui.Input(user).Label("User name").Required().Loading(user.Checking()).Help("\"ana\" and \"admin\" are taken."),
					ui.Input(password).Label("Password").Type("password").Required(),
					ui.Input(confirm).Label("Repeat the password").Type("password").Required(),
					ui.HBox(ui.SubmitButton(account, "Create account"), ui.TextValue[string](created).Muted()).Gap(12).Align(ui.AlignCenter),
				).Class("sopro-v").Style("gap", "14px").Style("max-width", "360px")).Attr("data-testid", "async-demo"),
				`
user := ui.NewField(form, "user", "", ui.Required[string]("Choose a user name")).
    CheckAsync(300, func(v string, done func(string)) (cancel func()) {
        return api.Get("/users/"+v+"/taken", &taken, func(err error) {
            if taken { done("This name is taken") } else { done("") }
        })
    })

confirm := ui.NewField(form, "confirm", "")
confirm.Rule(func() string {
    if confirm.Get() != password.Get() {
        return "The passwords are different"
    }
    return ""
}, password)

ui.Input(user).Label("User name").Loading(user.Checking())`),
			list(
				"`CheckAsync` asks 300 ms after the last keystroke, and only about a value that the other validators accept and that is not the initial one.",
				"A new value abandons the question: the function returned by the check is called, and a late answer is ignored.",
				"`Submit` waits for the answers. If one refuses the value nothing is sent and focus goes to the field.",
				"`Rule` is a validator that reads other values. It runs again when one of them changes, so correcting the password clears the message of its confirmation.",
			),
		),
		section("Rows that repeat",
			example(
				html.Div(order.View(func(done func(error)) {
					saved.Set(strconv.Itoa(items.Len()) + " item(s) saved")
					done(nil)
				},
					ui.LeaveGuard(order.Dirty()),
					html.Div(core.For(items.Rows(), func(r *ui.ListRow[orderItem]) int { return r.ID }, func(r *ui.ListRow[orderItem]) core.Component {
						return ui.InputGroup(
							ui.Input(r.Fields.Product).Attr("aria-label", "Product").Placeholder("Product"),
							ui.NumberInput(r.Fields.Qty).Attr("aria-label", "Quantity").Min(1),
							ui.IconButton(icons.Trash()).Label("Remove the item").OnClick(func() { items.Remove(r) }),
						).Columns("1fr", "7em", "auto")
					})).Class("sopro-v").Style("gap", "10px"),
					html.P(html.TextOf(items.Error())).Class("sopro-field-error").Attr("role", "alert"),
					ui.HBox(
						ui.Button("Add an item").Icon(icons.Plus()).OnClick(func() { items.Add() }),
						ui.SubmitButton(order, "Save"),
						ui.Button("Reset").OnClick(order.Reset),
					).Gap(8).Wrap(),
					ui.HBox(ui.TextValue[string](state).Muted(), ui.TextValue[string](saved).Muted()).Gap(12),
				).Class("sopro-v").Style("gap", "14px").Style("max-width", "520px")).Attr("data-testid", "list-demo"),
				`
type item struct {
    Product *ui.Field[string]
    Qty     *ui.Field[int]
}
items := ui.NewFieldList(form, "items", func() item {
    return item{
        Product: ui.NewField(form, "product", "", ui.Required[string]("Name the product")),
        Qty:     ui.NewField(form, "qty", 1),
    }
}).Min(1, "Add at least one item")

core.For(items.Rows(), func(r *ui.ListRow[item]) int { return r.ID }, func(r *ui.ListRow[item]) core.Component {
    return ui.InputGroup(
        ui.Input(r.Fields.Product).Attr("aria-label", "Product"),
        ui.NumberInput(r.Fields.Qty).Attr("aria-label", "Quantity"),
        ui.IconButton(icons.Trash()).Label("Remove the item").OnClick(func() { items.Remove(r) }),
    )
})
ui.Button("Add an item").OnClick(func() { items.Add() })`),
			list(
				"The fields of a row are named after its position, `items.0.product`, and renamed when rows are removed or moved: a 422 answer of the server finds the right control.",
				"Adding, removing and moving rows makes the form dirty. `Reset` brings back the rows of the last `Init` or successful submission.",
				"`items.Init(n, fill)` creates the rows of a record that arrives; `Min` requires some; `Error` is the message of the list itself.",
			),
		),
		section("Leaving with changes not saved",
			code(`
// Closing or reloading the tab: the browser asks, in its own words.
form.View(save, ui.LeaveGuard(form.Dirty()), fields...)

// A link, Navigate or the back button: the application asks.
var leave func()
asking := reactive.NewSignal(false)
ctx.OnCleanup(r.Block(func(to router.Location, proceed func()) bool {
    if !form.Dirty().Get() {
        return false
    }
    leave = proceed
    asking.Set(true)
    return true
}))
ui.ConfirmDialog(asking, "Discard the changes?", func() { leave() }).
    Labels("Discard", "Keep editing").Danger()`),
			prose("The form above has a `LeaveGuard`: change a row and try to close the tab. No page can choose the text of that question, and a browser only asks after the user has interacted with the page."),
		),
	}
}
