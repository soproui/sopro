//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// customerForm creates a customer (id 0) or edits an existing one.
func customerForm(id int) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		form := ui.NewForm()
		name := ui.NewField(form, "name", "",
			ui.Required[string]("Enter the customer's name"), ui.MinLen(3, "Use at least 3 characters"))
		email := ui.NewField(form, "email", "",
			ui.Required[string]("Enter an e-mail address"), ui.Email("This does not look like an e-mail address"))
		plan := ui.NewField(form, "plan", "", ui.Required[string]("Choose a plan"))
		channel := ui.NewField(form, "channel", "email")
		notes := ui.NewField(form, "notes", "", ui.MaxLen(200, "Use at most 200 characters"))
		active := ui.NewField(form, "active", true)
		newsletter := ui.NewField(form, "newsletter", false)

		var cancelSave func()
		ctx.OnCleanup(func() {
			if cancelSave != nil {
				cancelSave()
			}
		})
		save := func(done func(error)) {
			c := Customer{Name: name.Get(), Email: email.Get(), Plan: plan.Get(), Channel: channel.Get(),
				Notes: notes.Get(), Active: active.Get(), Newsletter: newsletter.Get()}
			method, path := "POST", "/customers"
			if id != 0 {
				method, path = "PUT", "/customers/"+strconv.Itoa(id)
			}
			cancelSave = client.Send(api, method, path, c, func(saved Customer, err error) {
				cancelSave = nil
				done(err) // shows field and form errors, re-enables the button
				if err == nil {
					toasts.Success(saved.Name + " was saved")
					navigate("/customers")
				}
			})
		}

		view := func() ui.Component {
			return ui.Card(form.View(save,
				ui.Grid(
					ui.Input(name).Label("Name").Required().Attr("autocomplete", "name").Attr(testID("name")),
					ui.Input(email).Label("E-mail").Type("email").Required().
						Help("Used to sign in and for invoices.").Attr("autocomplete", "email").Attr(testID("email")),
				).Columns(1).MD(ui.Columns(2)).Gap(16),
				ui.Grid(
					ui.Select(plan,
						ui.Option{Value: "", Label: "Choose…"},
						ui.Option{Value: "free", Label: "Free"},
						ui.Option{Value: "pro", Label: "Pro"},
						ui.Option{Value: "enterprise", Label: "Enterprise"},
					).Label("Plan").Required().Attr(testID("plan")),
					ui.RadioGroup(channel,
						ui.Option{Value: "email", Label: "E-mail"},
						ui.Option{Value: "phone", Label: "Phone"},
					).Label("Preferred contact"),
				).Columns(1).MD(ui.Columns(2)).Gap(16),
				ui.TextArea(notes).Label("Notes").Rows(3).Attr(testID("notes")),
				ui.Switch(active).Label("Active").Help("Inactive customers cannot sign in."),
				ui.Checkbox(newsletter).Label("Send the monthly newsletter"),
				ui.HBox(
					ui.SubmitButton(form, "Save").Attr(testID("save")),
					ui.Button("Cancel").Attr(testID("cancel")).OnClick(func() { navigate("/customers") }),
					core.If(form.Submitting(), ui.Spinner("Saving").Size(ui.Small), nil),
				).Gap(8).Align(ui.AlignCenter),
			).Attr(testID("customer-form")))
		}

		if id == 0 {
			return ui.VBox(title("New customer"), view()).Gap(24)
		}

		// Editing: load the record first, and say so while it loads.
		record := client.NewResource(ctx.Scope(), func(done func(Customer, error)) func() {
			return client.Get(api, "/customers/"+strconv.Itoa(id), done)
		})
		reactive.NewEffect(ctx.Scope(), func() {
			if c := record.Data().Get(); c.ID != 0 {
				reactive.Batch(func() {
					name.Init(c.Name)
					email.Init(c.Email)
					plan.Init(c.Plan)
					channel.Init(c.Channel)
					notes.Init(c.Notes)
					active.Init(c.Active)
					newsletter.Init(c.Newsletter)
				})
			}
		}, record.Data())

		return core.Switch(record.State(), func(s client.State) ui.Component {
			switch {
			case s == client.Loading:
				return ui.VBox(title("Edit customer"),
					ui.Card(ui.HBox(ui.Spinner("Loading customer"), ui.Text("Loading…").Muted()).Gap(12).Align(ui.AlignCenter)),
				).Gap(24)
			case s == client.Failed && client.IsStatus(record.Err(), 404):
				return notFound("/customers/" + strconv.Itoa(id))
			case s == client.Failed:
				return ui.VBox(title("Edit customer"), errorBox(record.Err(), record.Reload)).Gap(24)
			}
			return ui.VBox(title("Edit customer"), view()).Gap(24)
		})
	})
}
