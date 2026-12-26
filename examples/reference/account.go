//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/router"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
)

// profilePage edits the signed-in user. The server validates on its own
// and its messages land next to the fields they are about.
// accountLayout goes around the pages of the account: a row of links to
// them, above the one shown.
func accountLayout(_ router.Params, outlet core.Component) core.Component {
	return core.Func(func(ctx *core.Context) core.Component {
		link := func(path, text string) ui.Component {
			current := reactive.NewComputed(ctx.Scope(), func() bool { return app.Path().Get() == path }, app.Path())
			return app.Link(path, ui.Text(text)).Class("ref-account-link").BindAttrWhen("aria-current", "page", current)
		}
		return ui.VBox(
			html.Nav(link("/profile", "Profile"), link("/preferences", "Preferences")).
				Class("ref-account-nav").Attr("aria-label", "Account").Attr(testID("account-nav")),
			outlet,
		).Gap(16)
	})
}

func profilePage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		profile := client.NewResource(ctx.Scope(), func(done func(Profile, error)) func() {
			return client.Get(api, "/profile", done)
		})
		return ui.VBox(
			admin.PageHeader("Profile").Description("How you appear in this application."),
			loaded(profile, "your profile", "", profileForm),
		).Gap(24)
	})
}

func profileForm(p Profile) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		form := ui.NewForm()
		name := ui.NewField(form, "name", p.Name,
			ui.Required[string]("Enter your name"), ui.MinLen(3, "Use at least 3 characters"))
		email := ui.NewField(form, "email", p.Email,
			ui.Required[string]("Enter an e-mail address"), ui.Email("This does not look like an e-mail address"))
		phone := ui.NewField(form, "phone", p.Phone)
		bio := ui.NewField(form, "bio", p.Bio, ui.MaxLen(280, "Use at most 280 characters"))
		notify := ui.NewField(form, "notify_email", p.NotifyEmail)

		var cancel func()
		ctx.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
		save := func(done func(error)) {
			body := Profile{Name: name.Get(), Email: email.Get(), Phone: phone.Get(), Bio: bio.Get(), NotifyEmail: notify.Get()}
			cancel = client.Send(api, "PUT", "/profile", body, func(saved Profile, err error) {
				cancel = nil
				done(err)
				if err == nil {
					user.Set(saved) // the user menu and the footer follow
					toasts.Success("Your profile was saved")
				}
			})
		}

		return ui.Card(form.View(save,
			facts(fact("Role", ui.Text(p.Role))),
			ui.Grid(
				ui.Input(name).Label("Name").Required().Attr("autocomplete", "name").Attr(testID("profile-name")),
				ui.Input(email).Label("E-mail").Type("email").Required().
					Attr("autocomplete", "email").Attr(testID("profile-email")),
			).Columns(1).MD(ui.Columns(2)).Gap(16),
			ui.Input(phone).Label("Phone").Type("tel").Attr("autocomplete", "tel").Attr(testID("profile-phone")),
			ui.TextArea(bio).Label("About you").Rows(3).Help("Up to 280 characters.").Attr(testID("profile-bio")),
			ui.Switch(notify).Label("E-mail me about new orders"),
			ui.HBox(
				ui.SubmitButton(form, "Save profile").Attr(testID("profile-save")),
				ui.Button("Discard changes").Disabled(not(ctx, form.Dirty())).Attr(testID("profile-reset")).OnClick(form.Reset),
				core.If(form.Submitting(), ui.Spinner("Saving").Size(ui.Small), nil),
			).Gap(8).Align(ui.AlignCenter).Wrap(),
		).Attr(testID("profile-form")))
	})
}

func not(ctx *core.Context, v reactive.Value[bool]) reactive.Value[bool] {
	return reactive.NewComputed(ctx.Scope(), func() bool { return !v.Get() }, v)
}

// notificationsPage lists the notifications and marks them as read. Each
// action answers with the whole list, which replaces the local one without
// another request.
func notificationsPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		inbox := client.NewResource(sc, func(done func(Inbox, error)) func() {
			return client.Get(api, "/notifications", done)
		})
		items := reactive.NewComputedFunc(sc, func() []Notification { return inbox.Data().Get().Items }, nil, inbox.Data())
		none := reactive.NewComputed(sc, func() bool { return inbox.Data().Get().Unread == 0 }, inbox.Data())
		reactive.NewEffect(sc, func() {
			if inbox.State().Get() == client.Ready {
				unread.Set(inbox.Data().Get().Unread) // the bell follows
			}
		}, inbox.State(), inbox.Data())

		var cancel func()
		ctx.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
		mark := func(path string) {
			if cancel != nil {
				cancel()
			}
			cancel = client.Send(api, "POST", path, nil, func(in Inbox, err error) {
				cancel = nil
				if err != nil {
					toasts.Error("Could not update the notifications: " + err.Error())
					return
				}
				inbox.Set(in)
			})
		}

		return ui.VBox(
			admin.PageHeader("Notifications",
				ui.Button("Mark all as read").Disabled(none).Attr(testID("read-all")).
					OnClick(func() { mark("/notifications/read-all") }),
			).Description("Loaded when this page opens and after each action; nothing polls in the background."),
			loaded(inbox, "the notifications", "", func(Inbox) ui.Component {
				return ui.BoxAs("ul",
					core.For(items, func(n Notification) int { return n.ID }, func(n Notification) ui.Component {
						state := ui.Badge("read")
						var action ui.Component
						if !n.Read {
							state = ui.Badge("unread").Variant(ui.Info)
							action = ui.Button("Mark as read").Size(ui.Small).
								Label("Mark as read: " + n.Title).
								OnClick(func() { mark("/notifications/" + strconv.Itoa(n.ID) + "/read") })
						}
						return ui.BoxAs("li",
							ui.VBox(
								ui.HBox(ui.Text(n.Title).Bold(), state).Gap(8).Align(ui.AlignCenter).Wrap(),
								ui.Text(n.Body),
								ui.Text(n.Date).Muted().Class("ref-num"),
							).Gap(4).Grow(1),
							action,
						).Class("sopro-card", "sopro-h").Gap(12).Align(ui.AlignCenter).Attr(testID("notification"))
					}),
				).Class("sopro-v", "ref-list").Gap(12)
			}),
		).Gap(24)
	})
}

// reportPage shows orders counted and summed by a chosen dimension. The
// grouping is done by the server; this page shows the rows it is given.
func reportPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		form := ui.NewForm()
		group := ui.NewField(form, "group", "month")
		report := client.NewResource(sc, func(done func(Report, error)) func() {
			return client.Get(api, "/reports/sales?group="+group.Get(), done)
		}, group)
		rows := reactive.NewComputedFunc(sc, func() []ReportRow { return report.Data().Get().Rows }, nil, report.Data())
		loading := reactive.NewComputed(sc, func() bool { return report.State().Get() == client.Loading }, report.State())
		failed := reactive.NewComputed(sc, func() bool { return report.State().Get() == client.Failed }, report.State())

		return ui.VBox(
			admin.PageHeader("Reports").Description("Sales by month, by order status or by customer plan. Canceled orders add nothing to the amount."),
			ui.Card(
				ui.HBox(
					ui.Box(ui.Select(group,
						ui.Option{Value: "month", Label: "Month"},
						ui.Option{Value: "status", Label: "Order status"},
						ui.Option{Value: "plan", Label: "Customer plan"},
					).Label("Group by").Attr(testID("group"))).MinWidth(ui.Px(200)),
					core.If(loading, ui.Spinner("Loading the report").Size(ui.Small), nil),
				).Gap(12).Align(ui.AlignEnd).Wrap(),
				core.If(failed, core.Func(func(*core.Context) ui.Component {
					return errorBox(report.Err(), report.Reload)
				}), nil),
				ui.Box(ui.Table(rows, func(r ReportRow) string { return r.Label },
					ui.Column[ReportRow]{Title: "Group", Cell: func(r ReportRow) ui.Component { return ui.Text(r.Label) }},
					ui.Column[ReportRow]{Title: "Orders", End: true, Cell: func(r ReportRow) ui.Component {
						return ui.Text(strconv.Itoa(r.Orders)).Class("ref-num")
					}},
					ui.Column[ReportRow]{Title: "Amount", End: true, Cell: func(r ReportRow) ui.Component {
						return ui.Text(money(r.TotalCents)).Class("ref-num")
					}},
				).Caption("Sales").Busy(loading).Class("report-table").
					Empty(ui.EmptyState("No orders", "There is nothing to report yet."))).Class("ref-scroll"),
				ui.HBox(
					ui.Text("Total").Bold(),
					ui.Spacer(),
					ui.TextFunc(report.Data(), func(r Report) string {
						return count(r.Total.Orders, "order", "orders") + " · " + money(r.Total.TotalCents)
					}).Bold().Attr(testID("report-total")),
				).Gap(12).Align(ui.AlignCenter).Wrap(),
			).Class("sopro-v").Gap(16),
		).Gap(24)
	})
}
