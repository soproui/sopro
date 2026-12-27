//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

type share struct {
	name, path string
	writable   bool
	recycle    bool
	system     bool
}

var shares = []share{
	{name: "Accounting", path: "/srv/accounting", writable: true, recycle: true},
	{name: "Projects", path: "/srv/projects", writable: true},
	{name: "Warehouse", path: "/srv/warehouse", writable: true, recycle: true},
	{name: "Public", path: "/srv/public"},
	{name: "sysvol", path: "/var/sysvol", system: true},
}

func shareCard(s share) ui.Component {
	access := ui.Chip("Read only").Variant(ui.Warning).Icon(icons.Book())
	if s.writable {
		access = ui.Chip("Read and write").Variant(ui.Success).Icon(icons.Pencil())
	}
	chips := []ui.Component{access}
	if s.recycle {
		chips = append(chips, ui.Chip("Recycle bin").Variant(ui.Info).Icon(icons.Trash()))
	}
	if s.system {
		chips = append(chips, ui.Chip("System").Icon(icons.Grid()))
	}
	return ui.Card(
		ui.HBox(icons.Folder(),
			ui.VBox(ui.Heading(s.name).Level(2), ui.Text(s.path).Muted()),
			ui.Spacer(),
			ui.IconButton(icons.File()).Label("Files of "+s.name).Variant(ui.Ghost).Size(ui.Small).
				OnClick(func() { navigate("/files?share=" + s.name) }),
			ui.IconButton(icons.Pencil()).Label("Edit "+s.name).Variant(ui.Ghost).Size(ui.Small).
				OnClick(func() { toasts.Info("A form for the share " + s.name) }),
		).Gap(10).Align(ui.AlignCenter),
		ui.HBox(chips...).Gap(8).Wrap(),
	).Gap(12).Attr(testID("share"))
}

func sharesPage() ui.Component {
	cards := make([]ui.Component, len(shares))
	for i, s := range shares {
		cards[i] = shareCard(s)
	}
	return ui.VBox(
		heading("Shares", ui.Button("New share").Variant(ui.Primary).Icon(icons.Plus()).
			OnClick(func() { toasts.Info("A form for a new share") })),
		ui.Grid(cards...).Columns(1).MD(ui.Columns(2)).XL(ui.Columns(3)).Gap(16),
	).Gap(20)
}
