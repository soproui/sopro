//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

// Recipes: small complete screens, with their data in memory, that put the
// components together the way an administrative application does.

type person struct {
	ID                int
	Name, Email, Plan string
}

var planOptions = []ui.Option{{Value: "free", Label: "Free"}, {Value: "team", Label: "Team"}, {Value: "enterprise", Label: "Enterprise"}}

func seedPeople() *reactive.Signal[[]person] {
	return reactive.NewSignalFunc([]person{
		{1, "Ana Lima", "ana@example.com", "team"},
		{2, "Bruno Costa", "bruno@example.com", "free"},
		{3, "Carla Dias", "carla@example.com", "enterprise"},
	}, nil)
}

// ---- A registry: list, form in a drawer, confirmation ----

func registryRecipe() ui.Component {
	people := seedPeople()
	editing := reactive.NewSignal(person{})
	open := reactive.NewSignal(false)
	removing := reactive.NewSignal(person{})
	confirming := reactive.NewSignal(false)
	nextID := 3

	// The form is built each time the drawer opens, from the record being
	// edited: a drawer mounts its body only while it is open.
	form := core.Func(func(*core.Context) ui.Component {
		p := editing.Get()
		f := ui.NewForm()
		name := ui.NewField(f, "name", p.Name, ui.Required[string]("Enter a name"), ui.MinLen(3, "Use at least 3 characters"))
		email := ui.NewField(f, "email", p.Email, ui.Required[string]("Enter an e-mail address"),
			ui.Email("This does not look like an e-mail address"),
			ui.Check(func(v string) bool {
				for _, other := range people.Get() {
					if other.Email == v && other.ID != p.ID {
						return false
					}
				}
				return true
			}, "This e-mail is already in use"))
		plan := ui.NewField(f, "plan", map[bool]string{true: "free", false: p.Plan}[p.Plan == ""])
		return f.View(func(done func(error)) {
			saved := person{p.ID, name.Get(), email.Get(), plan.Get()}
			people.Update(func(all []person) []person {
				out := append([]person(nil), all...)
				if saved.ID == 0 {
					nextID++
					saved.ID = nextID
					return append(out, saved)
				}
				for i := range out {
					if out[i].ID == saved.ID {
						out[i] = saved
					}
				}
				return out
			})
			done(nil)
			open.Set(false)
			toasts.Success(saved.Name + " was saved")
		},
			ui.Input(name).Label("Name").Required().Attr("data-testid", "person-name"),
			ui.Input(email).Label("E-mail").Type("email").Required().Attr("data-testid", "person-email"),
			ui.Select(plan, planOptions...).Label("Plan"),
			ui.HBox(
				ui.Button("Cancel").OnClick(func() { open.Set(false) }),
				ui.SubmitButton(f, "Save"),
			).Gap(8).Justify(ui.JustifyEnd),
		)
	})

	grid := ui.DataGrid(people, func(p person) int { return p.ID },
		ui.GridColumn[person]{ID: "name", Title: "Name", Cell: func(p person) ui.Component { return ui.Text(p.Name) }},
		ui.GridColumn[person]{ID: "email", Title: "E-mail", Cell: func(p person) ui.Component { return ui.Text(p.Email).Muted() }},
		ui.GridColumn[person]{ID: "plan", Title: "Plan", Cell: func(p person) ui.Component { return ui.Badge(p.Plan) }},
		ui.GridColumn[person]{ID: "actions", Title: "Actions", End: true, Width: "104px", Pin: ui.PinEnd,
			Cell: func(p person) ui.Component {
				return ui.HBox(
					ui.IconButton(icons.Pencil()).Label("Edit "+p.Name).Variant(ui.Ghost).Size(ui.Small).
						OnClick(func() { editing.Set(p); open.Set(true) }),
					ui.IconButton(icons.Trash()).Label("Delete "+p.Name).Variant(ui.Ghost).Size(ui.Small).
						OnClick(func() { removing.Set(p); confirming.Set(true) }),
				).Gap(4).Justify(ui.JustifyEnd)
			}},
	).Caption("Customers").Cards().
		Empty(ui.EmptyState("No customers", "Add the first one."))

	return page("Recipe: a registry",
		"A list, a form that opens beside it and a confirmation before deleting: the screen most administrative applications are made of.",
		section("Running",
			ui.Box(ui.VBox(
				ui.HBox(ui.Spacer(), ui.Button("New customer").Variant(ui.Primary).Icon(icons.Plus()).Attr("data-testid", "person-new").
					OnClick(func() { editing.Set(person{}); open.Set(true) })),
				grid,
				ui.Drawer(open, "Customer", form).Width(ui.Px(420)),
				ui.ConfirmDialog(confirming, "Delete the customer?", func() {
					gone := removing.Get()
					people.Update(func(all []person) []person {
						var out []person
						for _, p := range all {
							if p.ID != gone.ID {
								out = append(out, p)
							}
						}
						return out
					})
					toasts.Success(gone.Name + " was deleted")
				}, ui.TextFunc(removing, func(p person) string { return p.Name + " will be removed. This cannot be undone." })).
					Labels("Delete", "Cancel").Danger(),
			).Gap(12)).Class("doc-demo").Attr("data-testid", "registry"),
		),
		section("How it is made",
			list(
				"The rows are a signal. Saving and deleting replace the slice; the grid follows.",
				"`editing` holds the record the form is for: an empty one for a new customer. The form is a `core.Func` given to the drawer, which mounts its body when it opens, so every opening starts from a fresh form.",
				"Validators are plain functions. The one for the e-mail looks at the other rows; a real application would also let the server refuse, and show that with `done(err)`.",
				"For a short form, replace `ui.Drawer` with `ui.Dialog`: the arguments are the same.",
			),
			code(`
people := reactive.NewSignalFunc(load(), nil)
editing := reactive.NewSignal(Person{})
open := reactive.NewSignal(false)

form := core.Func(func(*core.Context) ui.Component {
    p := editing.Get()
    f := ui.NewForm()
    name := ui.NewField(f, "name", p.Name, ui.Required[string]("Enter a name"))
    email := ui.NewField(f, "email", p.Email,
        ui.Required[string]("Enter an e-mail address"),
        ui.Email("This does not look like an e-mail address"),
        ui.Check(func(v string) bool { return !taken(v, p.ID) }, "This e-mail is already in use"))
    plan := ui.NewField(f, "plan", p.Plan)

    return f.View(func(done func(error)) {
        save(Person{p.ID, name.Get(), email.Get(), plan.Get()}) // replaces the slice in people
        done(nil)
        open.Set(false)
        toasts.Success(name.Get() + " was saved")
    },
        ui.Input(name).Label("Name").Required(),
        ui.Input(email).Label("E-mail").Type("email").Required(),
        ui.Select(plan, plans...).Label("Plan"),
        ui.HBox(ui.Button("Cancel").OnClick(func() { open.Set(false) }), ui.SubmitButton(f, "Save")).
            Gap(8).Justify(ui.JustifyEnd),
    )
})

ui.VBox(
    ui.Button("New customer").Variant(ui.Primary).OnClick(func() { editing.Set(Person{}); open.Set(true) }),
    ui.DataGrid(people, func(p Person) int { return p.ID }, columns...).Cards(), // Edit sets editing and opens
    ui.Drawer(open, "Customer", form).Width(ui.Px(420)),
    ui.ConfirmDialog(confirming, "Delete the customer?", remove, warning).Labels("Delete", "Cancel").Danger(),
)`),
		),
	)
}

// ---- Master and detail ----

type invoice struct {
	ID       int
	Number   string
	Customer string
	Lines    int
}

type invoiceLine struct {
	ID    int
	Item  string
	Qty   int
	Cents int
}

func cents(n int) string {
	frac := strconv.Itoa(n % 100)
	if len(frac) < 2 {
		frac = "0" + frac
	}
	return "$" + strconv.Itoa(n/100) + "." + frac
}

func linesOf(inv invoice) []invoiceLine {
	items := []string{"Anchor bolt", "Bracket", "Cable tie", "Drill bit"}
	var out []invoiceLine
	for i := 0; i < inv.Lines; i++ {
		out = append(out, invoiceLine{inv.ID*10 + i, items[(inv.ID+i)%len(items)], 1 + (inv.ID+i)%4, 1250 * (1 + (inv.ID*3+i)%5)})
	}
	return out
}

func masterDetailRecipe() ui.Component {
	invoices := reactive.NewSignalFunc([]invoice{
		{1, "INV-1001", "Aurora Mills", 3}, {2, "INV-1002", "Brisa Logistics", 2}, {3, "INV-1003", "Cais Trading", 4},
	}, nil)
	current := reactive.NewSignal(invoice{})
	detail := func(inv invoice) ui.Component {
		if inv.ID == 0 {
			return ui.EmptyState("No invoice selected", "Choose an invoice to see its lines.")
		}
		rows := reactive.NewSignalFunc(linesOf(inv), nil)
		total := 0
		for _, l := range rows.Get() {
			total += l.Qty * l.Cents
		}
		return ui.VBox(
			ui.HBox(ui.Heading(inv.Number).Level(3), ui.Spacer(), ui.Text(cents(total)).Bold()).Align(ui.AlignCenter),
			ui.Text(inv.Customer).Muted(),
			ui.DataGrid(rows, func(l invoiceLine) int { return l.ID },
				ui.GridColumn[invoiceLine]{Title: "Item", Cell: func(l invoiceLine) ui.Component { return ui.Text(l.Item) }},
				ui.GridColumn[invoiceLine]{Title: "Quantity", End: true, Cell: func(l invoiceLine) ui.Component { return ui.Text(strconv.Itoa(l.Qty)) }},
				ui.GridColumn[invoiceLine]{Title: "Amount", End: true, Cell: func(l invoiceLine) ui.Component { return ui.Text(cents(l.Qty * l.Cents)) }},
			).Caption("Lines of "+inv.Number),
		).Gap(8)
	}
	return page("Recipe: master and detail",
		"A list on one side and what belongs to the chosen row on the other. The detail is a function of one signal.",
		section("Running",
			ui.Box(ui.Grid(
				ui.DataGrid(invoices, func(i invoice) int { return i.ID },
					ui.GridColumn[invoice]{Title: "Invoice", Cell: func(i invoice) ui.Component {
						return ui.Button(i.Number).Size(ui.Small).Label("Show " + i.Number).OnClick(func() { current.Set(i) })
					}},
					ui.GridColumn[invoice]{Title: "Customer", Cell: func(i invoice) ui.Component { return ui.Text(i.Customer) }},
				).Caption("Invoices"),
				ui.Card(core.Switch(current, detail)).Padding(16),
			).Columns(1).MD(ui.Columns(2)).Gap(16)).Class("doc-demo").Attr("data-testid", "master-detail"),
		),
		section("How it is made",
			list(
				"`current` is the selected row. `core.Switch` builds the detail again when it changes and disposes of the previous one, with whatever it was loading.",
				"In an application the detail usually loads from the server: create a `client.Resource` inside it, and leaving the row cancels the request.",
				"To keep the selection in the address, make `current` follow a route parameter instead of a signal.",
				"When the detail is small, an expandable row does the same in less space: see `Detail` on the data grid.",
			),
			code(`
current := reactive.NewSignal(Invoice{})

ui.Grid(
    ui.DataGrid(invoices, func(i Invoice) int { return i.ID },
        ui.GridColumn[Invoice]{Title: "Invoice", Cell: func(i Invoice) ui.Component {
            return ui.Button(i.Number).Size(ui.Small).OnClick(func() { current.Set(i) })
        }},
        ui.GridColumn[Invoice]{Title: "Customer", Cell: customer},
    ).Caption("Invoices"),

    ui.Card(core.Switch(current, func(i Invoice) ui.Component {
        if i.ID == 0 {
            return ui.EmptyState("No invoice selected", "Choose an invoice to see its lines.")
        }
        return InvoiceLines(i) // may load its own data
    })).Padding(16),
).Columns(1).MD(ui.Columns(2)).Gap(16) // side by side from 768px up`),
		),
	)
}

// ---- A query screen with bulk operations ----

type shipment struct {
	ID     int
	Code   string
	City   string
	Status string
}

func queryRecipe() ui.Component {
	all := reactive.NewSignalFunc([]shipment{
		{1, "SH-201", "Lisbon", "pending"}, {2, "SH-202", "Porto", "sent"}, {3, "SH-203", "Recife", "pending"},
		{4, "SH-204", "Luanda", "pending"}, {5, "SH-205", "Maputo", "sent"}, {6, "SH-206", "Lisbon", "pending"},
	}, nil)
	selected := ui.NewSelection[int]()
	filters := ui.NewForm()
	search := ui.NewField(filters, "search", "")
	status := ui.NewField(filters, "status", "")
	return page("Recipe: a query screen with bulk operations",
		"Filters above a list, and actions that apply to the rows the user selected.",
		section("Running",
			core.Func(func(ctx *core.Context) ui.Component {
				sc := ctx.Scope()
				shown := reactive.NewComputedFunc(sc, func() []shipment {
					var out []shipment
					for _, s := range all.Get() {
						if (status.Get() == "" || s.Status == status.Get()) &&
							(ui.ContainsFold(s.Code, search.Get()) || ui.ContainsFold(s.City, search.Get())) {
							out = append(out, s)
						}
					}
					return out
				}, nil, all, search, status)
				found := reactive.NewComputed(sc, func() int { return len(shown.Get()) }, shown)
				send := func() {
					ids := selected.Keys()
					all.Update(func(rows []shipment) []shipment {
						out := append([]shipment(nil), rows...)
						for i := range out {
							if selected.Has(out[i].ID) {
								out[i].Status = "sent"
							}
						}
						return out
					})
					selected.Clear()
					toasts.Success(strconv.Itoa(len(ids)) + " marked as sent")
				}
				return ui.Box(ui.VBox(
					ui.HBox(
						ui.Box(ui.Input(search).Label("Search").Placeholder("Code or city").Attr("data-testid", "query-search")).Grow(1).MinWidth(ui.Px(180)),
						ui.Box(ui.Select(status, ui.Option{Value: "", Label: "Any status"}, ui.Option{Value: "pending", Label: "Pending"},
							ui.Option{Value: "sent", Label: "Sent"}).Label("Status").Attr("data-testid", "query-status")).MinWidth(ui.Px(160)),
					).Gap(12).Align(ui.AlignEnd).Wrap(),
					ui.SelectionBar(selected, func(n int) string { return strconv.Itoa(n) + " selected" },
						ui.Button("Mark as sent").Size(ui.Small).Variant(ui.Primary).Attr("data-testid", "query-send").OnClick(send),
						ui.Button("Clear selection").Size(ui.Small).OnClick(selected.Clear),
					),
					ui.DataGrid(shown, func(s shipment) int { return s.ID },
						ui.GridColumn[shipment]{Title: "Shipment", Cell: func(s shipment) ui.Component { return ui.Text(s.Code) }},
						ui.GridColumn[shipment]{Title: "City", Cell: func(s shipment) ui.Component { return ui.Text(s.City) }},
						ui.GridColumn[shipment]{Title: "Status", Cell: func(s shipment) ui.Component {
							if s.Status == "sent" {
								return ui.Badge("sent").Variant(ui.Success)
							}
							return ui.Badge("pending").Variant(ui.Warning)
						}},
					).Caption("Shipments").Cards().Selection(selected).
						SelectionLabels("Select every shipment shown", func(s shipment) string { return "Select " + s.Code }).
						Empty(ui.EmptyState("No shipments found", "Try another search or status.")),
					ui.TextFunc(found, func(n int) string { return strconv.Itoa(n) + " shown" }).Muted().Attr("data-testid", "query-count"),
				).Gap(12)).Class("doc-demo").Attr("data-testid", "query")
			}),
		),
		section("How it is made",
			list(
				"The filters are fields of a form that is never submitted: a field is a reactive value, so the list can depend on it.",
				"`shown` is computed from the rows and the filters. With a server, the same fields go into the query of a `client.Resource`, with `ui.Debounce` on the search so that typing does not send a request per letter.",
				"The selection is a set of keys, not of rows: it survives filtering, and the action applies to what is selected even if a filter hides it. Clear it when that would surprise the user.",
				"`SelectionBar` renders nothing while the selection is empty.",
			),
			code(`
selected := ui.NewSelection[int]()
filters := ui.NewForm()
search := ui.NewField(filters, "search", "")
status := ui.NewField(filters, "status", "")

shown := reactive.NewComputedFunc(ctx.Scope(), func() []Shipment {
    return filter(all.Get(), search.Get(), status.Get())
}, nil, all, search, status)

ui.VBox(
    ui.HBox(
        ui.Input(search).Label("Search").Placeholder("Code or city"),
        ui.Select(status, statuses...).Label("Status"),
    ).Gap(12).Align(ui.AlignEnd).Wrap(),

    ui.SelectionBar(selected, func(n int) string { return strconv.Itoa(n) + " selected" },
        ui.Button("Mark as sent").Variant(ui.Primary).OnClick(func() {
            markSent(selected.Keys()) // replaces the slice in all
            selected.Clear()
        }),
        ui.Button("Clear selection").OnClick(selected.Clear),
    ),

    ui.DataGrid(shown, func(s Shipment) int { return s.ID }, columns...).
        Cards().
        Selection(selected).
        Empty(ui.EmptyState("No shipments found", "Try another search or status.")),
).Gap(12)`),
		),
	)
}

// ---- Fields that depend on each other ----

var citiesOf = map[string][]ui.Option{
	"pt": {{Value: "lis", Label: "Lisbon"}, {Value: "opo", Label: "Porto"}},
	"br": {{Value: "rec", Label: "Recife"}, {Value: "sao", Label: "São Paulo"}},
	"ao": {{Value: "lua", Label: "Luanda"}},
}

func fieldsRecipe() ui.Component {
	return page("Recipe: fields that depend on each other",
		"A choice that changes the options of another field, a field that appears and becomes required, and a total calculated as the user types.",
		section("Running",
			core.Func(func(ctx *core.Context) ui.Component {
				sc := ctx.Scope()
				f := ui.NewForm()
				country := ui.NewField(f, "country", "pt")
				city := ui.NewField(f, "city", "lis", ui.Required[string]("Choose a city"))
				company := ui.NewField(f, "company", false)
				taxID := ui.NewField(f, "tax_id", "", ui.Check(func(v string) bool { return !company.Get() || v != "" }, "Enter the tax number of the company"))
				quantity := ui.NewField(f, "quantity", 2)
				price := ui.NewField(f, "price", int64(1250))
				// A new country invalidates the city.
				first := true
				reactive.NewEffect(sc, func() {
					if !first {
						city.Set("")
					}
					first = false
				}, country)
				total := reactive.NewComputed(sc, func() int { return quantity.Get() * int(price.Get()) }, quantity, price)
				return ui.Box(f.View(func(done func(error)) {
					toasts.Success("Order for " + cents(total.Get()) + " accepted")
					done(nil)
				},
					ui.Grid(
						ui.Select(country, ui.Option{Value: "pt", Label: "Portugal"}, ui.Option{Value: "br", Label: "Brazil"},
							ui.Option{Value: "ao", Label: "Angola"}).Label("Country").Attr("data-testid", "fields-country"),
						core.Switch(country, func(c string) ui.Component {
							return ui.Select(city, append([]ui.Option{{Value: "", Label: "Choose"}}, citiesOf[c]...)...).
								Label("City").Required().Attr("data-testid", "fields-city")
						}),
					).Columns(1).MD(ui.Columns(2)).Gap(12),
					ui.Switch(company).Label("Buying as a company").Attr("data-testid", "fields-company"),
					core.If(company, core.Func(func(*core.Context) ui.Component {
						return ui.Input(taxID).Label("Tax number").Required().Attr("data-testid", "fields-tax")
					}), nil),
					ui.Grid(
						ui.NumberInput(quantity).Label("Quantity").Min(1).Max(99),
						ui.CurrencyInput(price).Label("Unit price").Symbol("$"),
					).Columns(1).MD(ui.Columns(2)).Gap(12),
					ui.HBox(
						ui.TextFunc(total, func(n int) string { return "Total: " + cents(n) }).Bold().Attr("data-testid", "fields-total"),
						ui.Spacer(),
						ui.SubmitButton(f, "Place order"),
					).Align(ui.AlignCenter),
				)).Class("doc-demo").Attr("data-testid", "fields").MaxWidth(ui.Px(560))
			}),
		),
		section("How it is made",
			list(
				"Options that depend on another field: `core.Switch` on that field builds the dependent control again with its options. An effect clears the old value, which no longer means anything.",
				"A field that appears: `core.If` on the switch. Its validator looks at the switch too, so the field is only demanded while it is shown.",
				"A value calculated from fields: a computed value. Fields are reactive values, so they can be its dependencies.",
				"Amounts are integers of cents, in the field and in the calculation. Only the text shown has a decimal separator.",
			),
			code(`
f := ui.NewForm()
country := ui.NewField(f, "country", "pt")
city := ui.NewField(f, "city", "lis", ui.Required[string]("Choose a city"))
company := ui.NewField(f, "company", false)
taxID := ui.NewField(f, "tax_id", "",
    ui.Check(func(v string) bool { return !company.Get() || v != "" }, "Enter the tax number of the company"))
quantity := ui.NewField(f, "quantity", 2)
price := ui.NewField(f, "price", int64(1250)) // cents

first := true
reactive.NewEffect(sc, func() { // a new country invalidates the city
    if !first {
        city.Set("")
    }
    first = false
}, country)

total := reactive.NewComputed(sc, func() int { return quantity.Get() * int(price.Get()) }, quantity, price)

f.View(submit,
    ui.Select(country, countries...).Label("Country"),
    core.Switch(country, func(c string) ui.Component {
        return ui.Select(city, citiesOf(c)...).Label("City").Required()
    }),
    ui.Switch(company).Label("Buying as a company"),
    core.If(company, core.Func(func(*core.Context) ui.Component {
        return ui.Input(taxID).Label("Tax number").Required()
    }), nil),
    ui.NumberInput(quantity).Label("Quantity").Min(1).Max(99),
    ui.CurrencyInput(price).Label("Unit price").Symbol("$"),
    ui.TextFunc(total, func(n int) string { return "Total: " + money(n) }).Bold(),
    ui.SubmitButton(f, "Place order"),
)`),
		),
	)
}
