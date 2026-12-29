//go:build js && wasm

package main

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// The page of Form: the fields of a form, their checks and the submission.

// formDemoStack lays a form of an example as a column.
func formDemoStack(el *html.Element) *html.Element {
	return el.Class("sopro-v").Style("gap", "14px").Style("max-width", "360px")
}

// formDemoRejected is an error that names the fields it is about.
type formDemoRejected map[string]string

func (formDemoRejected) Error() string                    { return "The values were not accepted" }
func (e formDemoRejected) FieldErrors() map[string]string { return e }

// formDemoSend answers a submission later, the way a server would.
func formDemoSend(answer string, ms int, done func(error)) {
	dom.SetTimeout(ms, func() {
		switch answer {
		case "field error":
			done(formDemoRejected{"email": "This address is already registered"})
		case "general error":
			done(errors.New("The server did not answer"))
		default:
			done(nil)
		}
	})
}

func formDemoAnswers() []ui.Option {
	return []ui.Option{{Value: "saved", Label: "Saved"}, {Value: "field error", Label: "Field error"}, {Value: "general error", Label: "General error"}}
}

func formPage() ui.Component {
	return component("Form",
		"The fields of a form, their checks and the submission. A `Form` is made once, its fields are typed, and each control is bound to one.",
		formBasicSection(),
		formValidatorsSection(),
		formFieldSection(),
		formRulesSection(),
		formAsyncSection(),
		formSubmitSection(),
		formResetSection(),
		formRowsSection(),
		formRemoveSection(),
		formGuardSection(),
		formPlaygroundSection(),
		section("Properties and methods",
			api("NewForm Form SubmitButton"),
			api("NewField NewFieldFunc NewListField Field"),
			api("Required MinLen MaxLen Email Check NotEmpty"),
			api("NewFieldList FieldList LeaveGuard"),
			prose("A row of a `FieldList` is a `ListRow`: `ID` identifies it while it exists and `Fields` is what the function of the list returned."),
		),
		section("Keyboard and accessibility",
			list(
				"Enter in a field submits the form, as does the submit button.",
				"A submission that fails validation moves the focus to the first invalid field that has a control.",
				"The message of the form is shown above the fields, with the role `alert`. The message of a field is under its control, in a polite live region.",
				"The browser's own validation is turned off with `novalidate`: the messages are the ones of the fields.",
			),
		),
		section("Related components", related("input", "fieldset", "form-section", "number-input")),
	)
}

func formBasicSection() ui.Component {
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"))
	saved := reactive.NewSignal("")
	return section("Basic usage",
		example(
			html.Div(formDemoStack(form.View(func(done func(error)) {
				saved.Set("Saved: " + name.Get())
				done(nil)
			},
				ui.FormSection("Billing", ui.Input(name).Label("Name").Required()),
				ui.TextFunc(name, func(v string) string {
					if v == "" {
						return "No invoice recipient yet"
					}
					return "Invoice recipient: " + v
				}).Muted(),
				ui.HBox(ui.SubmitButton(form, "Save"), ui.TextValue[string](saved).Muted()).Gap(12).Align(ui.AlignCenter).Wrap(),
			))),
			`
import "github.com/soproui/sopro/ui"

form := ui.NewForm()
name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"))

form.View(func(done func(error)) {
    // save name.Get(), then report the outcome
    done(nil)
},
    ui.FormSection("Billing", ui.Input(name).Label("Name").Required()),
 ui.TextFunc(name, func(v string) string { if v == "" { return "No invoice recipient yet" }; return "Invoice recipient: " + v }).Muted(),
    ui.SubmitButton(form, "Save"),
)`),
		pageLink("/recipes/fields", ui.Text("Dependent fields and totals")),
		prose("`NewForm` and `NewField` are called outside any `Mount`, so the values survive when the controls are built again."),
	)
}

func formValidatorsSection() ui.Component {
	form := ui.NewForm()
	name := ui.NewField(form, "name", "", ui.Required[string]("Enter a name"), ui.MinLen(3, "Use at least 3 characters"), ui.MaxLen(20, "Use at most 20 characters"))
	email := ui.NewField(form, "email", "", ui.Email("This is not an e-mail address"))
	code := ui.NewField(form, "code", "", ui.Check(func(v string) bool { return v == "" || strings.HasPrefix(v, "BR-") }, "Start the code with BR-"))
	days := ui.NewListField(form, "days", []string{}, ui.NotEmpty[string]("Pick at least one day"))
	terms := ui.NewField(form, "terms", false, ui.Required[bool]("Accept the terms"))
	return section("Validators",
		prose("A validator is a function from the value to a message, or `\"\"` when the value is accepted. They run in the order given and the first message is the one shown. A field shows it after the user left the control or the form was validated."),
		example(
			narrow(
				ui.Input(name).Label("Name").Required(),
				ui.Input(email).Label("E-mail").Type("email"),
				ui.Input(code).Label("Code").Help("Optional. Starts with BR-."),
				ui.CheckboxGroup(days, ui.Option{Value: "mon", Label: "Monday"}, ui.Option{Value: "fri", Label: "Friday"}).Label("Days").Required().Inline(),
				ui.Checkbox(terms).Label("I accept the terms").Required(),
				ui.HBox(
					ui.Button("Validate").OnClick(func() { form.Validate() }),
					ui.Button("Reset").Variant(ui.Ghost).OnClick(form.Reset),
				).Gap(8),
			),
			`
name := ui.NewField(form, "name", "",
    ui.Required[string]("Enter a name"),
    ui.MinLen(3, "Use at least 3 characters"),
    ui.MaxLen(20, "Use at most 20 characters"))
email := ui.NewField(form, "email", "", ui.Email("This is not an e-mail address"))
code := ui.NewField(form, "code", "", ui.Check(func(v string) bool {
    return v == "" || strings.HasPrefix(v, "BR-")
}, "Start the code with BR-"))
days := ui.NewListField(form, "days", []string{}, ui.NotEmpty[string]("Pick at least one day"))
terms := ui.NewField(form, "terms", false, ui.Required[bool]("Accept the terms"))

ui.Button("Validate").OnClick(func() { form.Validate() })
ui.Button("Reset").OnClick(form.Reset)`),
		list(
			"`Required` rejects the zero value of the type: an empty string or one of spaces only, `false`, `0`.",
			"`MinLen` and `Email` accept the empty string: add `Required` when it must be filled in.",
			"`Email` is a plausibility check. Only the server knows if an address works.",
		),
	)
}

func formFieldSection() ui.Component {
	form := ui.NewForm()
	name := ui.NewField(form, "name", "Ana", ui.Required[string]("Enter a name"))
	tags := ui.NewFieldFunc(form, "tags", []string{"new"}, slices.Equal[[]string])
	changes := reactive.NewSignal(0)
	return section("Fields as values",
		prose("A field is a reactive value: it is read, written and followed as any other. `Init` sets a value and makes it the initial one, for a record that arrived from the server."),
		example(
			core.Func(func(ctx *core.Context) ui.Component {
				sc := ctx.Scope()
				ctx.OnCleanup(name.Subscribe(func() { changes.Set(changes.Get() + 1) }))
				state := reactive.NewComputed(sc, func() string {
					return "Get() " + strconv.Quote(name.Get()) +
						", Name() " + name.Name() +
						", Error() " + strconv.Quote(name.Error().Get()) +
						", Dirty() " + strconv.FormatBool(form.Dirty().Get())
				}, name, name.Error(), form.Dirty())
				return narrow(
					ui.Input(name).Label("Name"),
					ui.TextValue[string](state).Muted(),
					ui.TextFunc(changes, func(n int) string { return "Changes heard: " + strconv.Itoa(n) }).Muted(),
					ui.TextFunc(tags, func(v []string) string { return "Tags: " + strings.Join(v, ", ") }).Muted(),
					ui.HBox(
						ui.Button("Set").OnClick(func() { name.Set("") }),
						ui.Button("Touch").OnClick(name.Touch),
						ui.Button("Init").OnClick(func() { name.Init("Bia") }),
						ui.Button("Add a tag").OnClick(func() {
							tags.Set(append(slices.Clone(tags.Get()), "tag"+strconv.Itoa(len(tags.Get()))))
						}),
						ui.Button("Reset").Variant(ui.Ghost).OnClick(form.Reset),
					).Gap(8).Wrap(),
				)
			}),
			`
name := ui.NewField(form, "name", "Ana", ui.Required[string]("Enter a name"))
// A slice cannot be compared with ==: say what makes two values the same.
tags := ui.NewFieldFunc(form, "tags", []string{"new"}, slices.Equal[[]string])

name.Get()     // the value
name.Name()    // the name the server sees
name.Error()   // the message on screen, a reactive.Value[string]
form.Dirty()   // true while a field differs from its initial value
stop := name.Subscribe(func() { /* it changed */ })

name.Set("")   // as if the user had typed it
name.Touch()   // lets the message show
name.Init("Bia") // a new initial value: the field is not dirty
form.Reset()   // back to the initial values, messages cleared`),
		prose("The function given to `NewFieldFunc` also decides whether a new value is a change: a value it calls equal to the current one is not stored."),
	)
}

func formRulesSection() ui.Component {
	form := ui.NewForm()
	first := ui.NewField(form, "first", 10)
	last := ui.NewField(form, "last", 20)
	last.Rule(func() string {
		if last.Get() < first.Get() {
			return "The last number is smaller than the first"
		}
		return ""
	}, first)
	return section("Rules between fields",
		prose("`Rule` adds a validator that reads other values. It runs again when one of them changes, so the message follows them."),
		example(
			narrow(
				ui.NumberInput(first).Label("First number"),
				ui.NumberInput(last).Label("Last number"),
				ui.Button("Validate").OnClick(func() { form.Validate() }),
			),
			`
first := ui.NewField(form, "first", 10)
last := ui.NewField(form, "last", 20)

last.Rule(func() string {
    if last.Get() < first.Get() {
        return "The last number is smaller than the first"
    }
    return ""
}, first)`),
	)
}

func formAsyncSection() ui.Component {
	form := ui.NewForm()
	user := ui.NewField(form, "user", "", ui.Required[string]("Choose a user name")).
		CheckAsync(300, func(v string, done func(string)) (cancel func()) {
			return dom.SetTimeout(600, func() {
				if v == "admin" {
					done("This name is taken")
				} else {
					done("")
				}
			})
		})
	sent := reactive.NewSignal("")
	return section("Checks that take time",
		prose("`CheckAsync` asks something that answers later, such as a server. `Checking` is true while it waits, and `Submit` waits for the answer."),
		example(
			html.Div(formDemoStack(form.View(func(done func(error)) {
				sent.Set("Sent: " + user.Get())
				done(nil)
			},
				ui.Input(user).Label("User name").Required().Loading(user.Checking()).Help("\"admin\" is taken."),
				ui.HBox(ui.SubmitButton(form, "Create"), ui.TextValue[string](sent).Muted()).Gap(12).Align(ui.AlignCenter).Wrap(),
			))),
			`
user := ui.NewField(form, "user", "", ui.Required[string]("Choose a user name")).
    CheckAsync(300, func(v string, done func(string)) (cancel func()) {
        // Ask the server, call done with a message or "",
        // and return what abandons the question.
        return dom.SetTimeout(600, func() {
            if v == "admin" {
                done("This name is taken")
            } else {
                done("")
            }
        })
    })

ui.Input(user).Label("User name").Loading(user.Checking())`),
		list(
			"The question is asked 300 ms after the last change, only for a value the other validators accept and that is not the initial one.",
			"A new value abandons the question: the function the check returned is called, and a late answer is ignored.",
		),
	)
}

func formSubmitSection() ui.Component {
	form := ui.NewForm()
	email := ui.NewField(form, "email", "ana@example.com", ui.Required[string]("Enter an e-mail"), ui.Email("This is not an e-mail address"))
	answer := ui.NewField(ui.NewForm(), "answer", "saved")
	result := reactive.NewSignal("")
	send := func(done func(error)) {
		result.Set("")
		formDemoSend(answer.Get(), 1200, func(err error) {
			if err == nil {
				result.Set("Saved")
			}
			done(err)
		})
	}
	return section("Submission, waiting and failure",
		prose("`Submit` validates and, if the form is valid, calls the function that sends. While it has not called `done`, `Submitting` is true, the submit button is disabled and further submissions are ignored."),
		example(
			core.Func(func(ctx *core.Context) ui.Component {
				status := reactive.NewComputed(ctx.Scope(), func() string {
					if form.Submitting().Get() {
						return "Sending…"
					}
					return result.Get()
				}, form.Submitting(), result)
				return ui.VBox(
					ui.RadioGroup(answer, formDemoAnswers()...).Label("What the server answers").Inline(),
					formDemoStack(form.View(send,
						ui.Input(email).Label("E-mail").Type("email").Disabled(form.Submitting()),
						ui.HBox(
							ui.SubmitButton(form, "Save"),
							ui.TextValue[string](status).Muted(),
						).Gap(12).Align(ui.AlignCenter).Wrap(),
					)),
					ui.HBox(
						ui.Button("Submit from outside").OnClick(func() { form.Submit(send) }),
						ui.Button("SetError: general").Variant(ui.Ghost).OnClick(func() { form.SetError(errors.New("The session has ended")) }),
						ui.Button("SetError: field").Variant(ui.Ghost).OnClick(func() {
							form.SetError(formDemoRejected{"email": "This address is blocked", "plan": "Unknown plan"})
						}),
					).Gap(8).Wrap(),
					ui.TextFunc(form.Error(), func(msg string) string { return "Error() " + strconv.Quote(msg) }).Muted(),
				).Gap(14)
			}),
			`
send := func(done func(error)) {
    api.Do("POST", "/customers", payload(), done)
}

form.View(send,
    ui.Input(email).Label("E-mail").Disabled(form.Submitting()),
    ui.SubmitButton(form, "Save"), // disabled while Submitting
)

form.Submit(send)  // the same submission, from anywhere
form.SetError(err) // shows an error as a failed submission does
form.Error()       // the message that belongs to no field`),
		list(
			"An error that has a method `FieldErrors() map[string]string` sends each message to the field with that name. What matches no field goes to the message of the form.",
			"The message of a field that came from the server is cleared when the value changes.",
			"A successful submission makes the values that were sent the initial ones. A field edited while the request was out stays dirty.",
		),
	)
}

func formResetSection() ui.Component {
	form := ui.NewForm()
	title := ui.NewField(form, "title", "Invoice 214")
	paid := ui.NewField(form, "paid", false)
	return section("Reset and unsaved changes",
		prose("`Dirty` is true while a field differs from its initial value. `Reset` brings the initial values back and clears the messages."),
		example(
			core.Func(func(ctx *core.Context) ui.Component {
				clean := reactive.NewComputed(ctx.Scope(), func() bool { return !form.Dirty().Get() }, form.Dirty())
				return narrow(
					ui.Input(title).Label("Title"),
					ui.Switch(paid).Label("Paid"),
					ui.Button("Discard changes").Disabled(clean).OnClick(form.Reset),
				)
			}),
			`
clean := reactive.NewComputed(scope, func() bool { return !form.Dirty().Get() }, form.Dirty())

ui.Button("Discard changes").Disabled(clean).OnClick(form.Reset)

form.ClearError() // only the message above the fields; the values stay`),
	)
}

type formDemoItem struct {
	Product *ui.Field[string]
	Qty     *ui.Field[int]
}

func formRowsSection() ui.Component {
	form := ui.NewForm()
	items := ui.NewFieldList(form, "items", func() formDemoItem {
		return formDemoItem{
			Product: ui.NewField(form, "product", "", ui.Required[string]("Name the product")),
			Qty:     ui.NewField(form, "qty", 1),
		}
	}).Min(1, "Add at least one item")
	items.Init(1, nil)
	saved := reactive.NewSignal("")
	return section("Rows that repeat",
		prose("A `FieldList` is a part of a form that repeats. One function creates the fields of a row; rows are added, removed and moved, and their fields are named after the position, such as `items.1.qty`."),
		example(
			core.Func(func(ctx *core.Context) ui.Component {
				count := reactive.NewComputed(ctx.Scope(), func() string {
					return "Len() " + strconv.Itoa(items.Len())
				}, items.Rows())
				return html.Div(form.View(func(done func(error)) {
					var names []string
					for _, r := range items.Rows().Get() {
						names = append(names, r.Fields.Product.Name())
					}
					saved.Set("Sent " + strings.Join(names, ", "))
					done(nil)
				},
					html.Div(core.For(items.Rows(), func(r *ui.ListRow[formDemoItem]) int { return r.ID }, func(r *ui.ListRow[formDemoItem]) core.Component {
						return ui.VBox(
							ui.Input(r.Fields.Product).Attr("aria-label", "Product").Placeholder("Product"),
							ui.HBox(
								ui.NumberInput(r.Fields.Qty).Attr("aria-label", "Quantity").Min(1),
								ui.Button("Up").Variant(ui.Ghost).OnClick(func() {
									items.Move(r, slices.Index(items.Rows().Get(), r)-1)
								}),
								ui.Button("Remove").Variant(ui.Ghost).OnClick(func() { items.Remove(r) }),
							).Gap(8).Wrap(),
						).Gap(6)
					})).Class("sopro-v").Style("gap", "14px"),
					html.P(html.TextOf(items.Error())).Class("sopro-field-error").Attr("role", "alert"),
					ui.HBox(
						ui.Button("Add an item").OnClick(func() { items.Add() }),
						ui.Button("Load an order").Variant(ui.Ghost).OnClick(func() {
							items.Init(2, func(i int, row formDemoItem) {
								row.Product.Init([]string{"Flour", "Sugar"}[i])
								row.Qty.Init(i + 2)
							})
						}),
						ui.SubmitButton(form, "Send"),
						ui.Button("Reset").Variant(ui.Ghost).OnClick(form.Reset),
					).Gap(8).Wrap(),
					ui.HBox(ui.TextValue[string](count).Muted(), ui.TextValue[string](saved).Muted()).Gap(12).Wrap(),
				).Class("sopro-v").Style("gap", "14px").Style("max-width", "420px"))
			}),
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
items.Init(1, nil) // one row, and not dirty

core.For(items.Rows(), func(r *ui.ListRow[item]) int { return r.ID }, func(r *ui.ListRow[item]) core.Component {
    return ui.VBox(
        ui.Input(r.Fields.Product).Attr("aria-label", "Product"),
        ui.NumberInput(r.Fields.Qty).Attr("aria-label", "Quantity").Min(1),
        ui.Button("Up").OnClick(func() { items.Move(r, slices.Index(items.Rows().Get(), r)-1) }),
        ui.Button("Remove").OnClick(func() { items.Remove(r) }),
    )
})

items.Add()     // a new row at the end
items.Len()     // how many rows
items.Error()   // the message of the list: Min, or the server's
items.Init(2, func(i int, row item) { // the rows of a saved record
    row.Product.Init(saved[i].Product)
    row.Qty.Init(saved[i].Qty)
})`),
	)
}

func formRemoveSection() ui.Component {
	form := ui.NewForm()
	company := ui.NewField(form, "company", false)
	return section("Fields that come and go",
		prose("A field stays in the form until `Remove` takes it out, even when its control is not on screen. Call it when the part that owns the field goes away for good."),
		example(
			narrow(
				ui.Switch(company).Label("Order for a company"),
				core.Switch(company, func(on bool) core.Component {
					if !on {
						return html.Text("")
					}
					return core.Func(func(ctx *core.Context) core.Component {
						tax := ui.NewField(form, "tax", "", ui.Required[string]("Enter the tax number"))
						ctx.OnCleanup(tax.Remove)
						return ui.Input(tax).Label("Tax number").Required()
					})
				}),
				ui.Button("Validate").OnClick(func() { form.Validate() }),
			),
			`
core.Switch(company, func(on bool) core.Component {
    if !on {
        return html.Text("")
    }
    return core.Func(func(ctx *core.Context) core.Component {
        tax := ui.NewField(form, "tax", "", ui.Required[string]("Enter the tax number"))
        ctx.OnCleanup(tax.Remove) // no longer validated once it is gone
        return ui.Input(tax).Label("Tax number").Required()
    })
})`),
	)
}

func formGuardSection() ui.Component {
	form := ui.NewForm()
	note := ui.NewField(form, "note", "")
	guard := ui.NewField(ui.NewForm(), "guard", false)
	return section("Leaving with unsaved changes",
		prose("`LeaveGuard` shows nothing. While it is mounted and the value given is true, the browser asks before the tab is closed or reloaded. The words are the browser's. It does not stop navigation inside the application: that is `Router.Block`."),
		example(
			narrow(
				ui.Switch(guard).Label("Guard this page"),
				ui.Input(note).Label("Note").Help("Type, then try to reload."),
				core.Switch(guard, func(on bool) core.Component {
					if !on {
						return html.Text("")
					}
					return ui.LeaveGuard(form.Dirty())
				}),
			),
			`
form.View(save,
    ui.LeaveGuard(form.Dirty()),
    ui.Input(note).Label("Note"),
)`),
	)
}

type formDemoState struct {
	answer, delay string
	lock, guard   bool
}

func formPlaygroundSection() ui.Component {
	k := newKnobs()
	answer := k.pick("Server answers", "saved", "field error", "general error")
	delay := k.pick("Delay", "short", "long")
	lock := k.flag("Disable fields while sending", true)
	guard := k.flag("LeaveGuard", false)
	form := ui.NewForm()
	email := ui.NewField(form, "email", "", ui.Required[string]("Enter an e-mail"), ui.Email("This is not an e-mail address"))
	accept := ui.NewField(form, "accept", false, ui.Required[bool]("Accept the terms"))
	result := reactive.NewSignal("")
	return section("Playground",
		playground("form-demo", k,
			func() formDemoState { return formDemoState{answer.Get(), delay.Get(), lock.Get(), guard.Get()} },
			func(s formDemoState) ui.Component {
				input := ui.Input(email).Label("E-mail").Type("email").Required()
				terms := ui.Checkbox(accept).Label("I accept the terms").Required()
				if s.lock {
					input.Disabled(form.Submitting())
					terms.Disabled(form.Submitting())
				}
				ms := 500
				if s.delay == "long" {
					ms = 3000
				}
				parts := []ui.Component{input, terms,
					ui.HBox(
						ui.SubmitButton(form, "Subscribe"),
						ui.Button("Reset").Variant(ui.Ghost).OnClick(func() { form.Reset(); result.Set("") }),
						ui.TextValue[string](result).Muted(),
					).Gap(12).Align(ui.AlignCenter).Wrap(),
				}
				if s.guard {
					parts = append(parts, ui.LeaveGuard(form.Dirty()))
				}
				return formDemoStack(form.View(func(done func(error)) {
					result.Set("Sending…")
					formDemoSend(s.answer, ms, func(err error) {
						result.Set("")
						if err == nil {
							result.Set("Saved")
						}
						done(err)
					})
				}, parts...))
			},
			func(s formDemoState) string {
				locked := when(s.lock, ".Disabled(form.Submitting())")
				return lines(
					"form.View(send, // answers: "+s.answer+", "+s.delay+" delay",
					"\t"+`ui.Input(email).Label("E-mail").Type("email").Required()`+locked+",",
					"\t"+`ui.Checkbox(accept).Label("I accept the terms").Required()`+locked+",",
					"\t"+`ui.SubmitButton(form, "Subscribe"),`,
					"\t"+`ui.Button("Reset").OnClick(form.Reset),`,
					when(s.guard, "\tui.LeaveGuard(form.Dirty()),"),
					")",
				)
			}),
	)
}
