//go:build js && wasm

package main

import (
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

func dotPage() ui.Component {
	online := reactive.NewSignal(true)
	return component("Dot", "A small colored mark for a state.",
		section("Basic usage",
			example(
				ui.HBox(ui.Dot(ui.Success), ui.Text("Online")).Gap(8).Align(ui.AlignCenter),
				imported(`
ui.HBox(ui.Dot(ui.Success), ui.Text("Online")).Gap(8).Align(ui.AlignCenter)`, "ui")),
			prose("A dot is not announced to a screen reader, and color alone says nothing to who does not tell colors apart: write the state beside it."),
		),
		section("Variants",
			example(
				ui.HBox(
					dotLabelled("", "Neutral"), dotLabelled(ui.Primary, "Primary"), dotLabelled(ui.Success, "Success"),
					dotLabelled(ui.Warning, "Warning"), dotLabelled(ui.Danger, "Danger"), dotLabelled(ui.Info, "Info"),
				).Gap(16).Wrap(),
				imported(`
ui.Dot("") // neutral
ui.Dot(ui.Primary)
ui.Dot(ui.Success)
ui.Dot(ui.Warning)
ui.Dot(ui.Danger)
ui.Dot(ui.Info)`, "ui")),
		),
		section("A state that changes",
			example(
				ui.VBox(
					core.Switch(online, func(is bool) core.Component {
						if is {
							return dotLabelled(ui.Success, "Connected")
						}
						return dotLabelled(ui.Danger, "Disconnected")
					}),
					ui.HBox(ui.Button("Toggle the connection").Size(ui.Small).OnClick(func() { online.Set(!online.Get()) })),
				).Gap(10),
				imported(`
core.Switch(online, func(is bool) core.Component {
    if is {
        return ui.HBox(ui.Dot(ui.Success), ui.Text("Connected"))
    }
    return ui.HBox(ui.Dot(ui.Danger), ui.Text("Disconnected"))
})`, "core", "ui")),
		),
		section("In a badge",
			example(
				ui.HBox(ui.Badge("Running").Variant(ui.Success).Dot(), ui.Badge("Stopped").Variant(ui.Danger).Dot()).Gap(8).Wrap(),
				imported(`
ui.Badge("Running").Variant(ui.Success).Dot()
ui.Badge("Stopped").Variant(ui.Danger).Dot()`, "ui")),
		),
		section("Attributes, class, variant and element",
			example(dotExtras(),
				imported(`
ui.Dot("").Variant(ui.Warning).Class("doc-wide").Attr("title", "Waiting for payment")

d := ui.Dot(ui.Success)
d.Element().Attr("data-state", "paid")

ui.Dot(ui.Info).Size(ui.Large) // no effect: the dot has one size`, "ui")),
			prose("`Attr`, `Class` and `Element` reach the element for what has no method. `Size` is accepted and changes nothing: the default stylesheet has one size of dot."),
		),
		section("Properties and methods", api("Dot Widget")),
		section("Related components", related("badge", "chip", "avatar")),
	)
}

func dotLabelled(v ui.Variant, label string) ui.Component {
	return ui.HBox(ui.Dot(v), ui.Text(label)).Gap(8).Align(ui.AlignCenter)
}

func dotExtras() ui.Component {
	d := ui.Dot(ui.Success)
	d.Element().Attr("data-state", "paid")
	return ui.HBox(
		ui.Dot("").Variant(ui.Warning).Class("doc-wide").Attr("title", "Waiting for payment"),
		ui.Text("Waiting"),
		d, ui.Text("Paid"),
		ui.Dot(ui.Info).Size(ui.Large), ui.Text("Large"),
	).Gap(8).Align(ui.AlignCenter).Wrap()
}

// iconsAll is every icon of package ui/icons, with its name.
var iconsAll = []struct {
	name string
	draw func() core.Component
}{
	{"Activity", icons.Activity}, {"Archive", icons.Archive}, {"ArrowDown", icons.ArrowDown},
	{"ArrowLeft", icons.ArrowLeft}, {"ArrowRight", icons.ArrowRight}, {"ArrowUp", icons.ArrowUp}, {"Ban", icons.Ban},
	{"Bell", icons.Bell}, {"Bolt", icons.Bolt}, {"Book", icons.Book}, {"Bookmark", icons.Bookmark},
	{"Briefcase", icons.Briefcase}, {"Building", icons.Building}, {"Calendar", icons.Calendar},
	{"Camera", icons.Camera}, {"Cart", icons.Cart}, {"Chart", icons.Chart}, {"Check", icons.Check},
	{"CheckCircle", icons.CheckCircle}, {"ChevronDown", icons.ChevronDown}, {"ChevronLeft", icons.ChevronLeft},
	{"ChevronRight", icons.ChevronRight}, {"ChevronUp", icons.ChevronUp}, {"Clock", icons.Clock},
	{"Close", icons.Close}, {"CloseCircle", icons.CloseCircle}, {"Cloud", icons.Cloud}, {"Code", icons.Code},
	{"Columns", icons.Columns}, {"Copy", icons.Copy}, {"CreditCard", icons.CreditCard}, {"Database", icons.Database},
	{"Download", icons.Download}, {"Drop", icons.Drop}, {"ExternalLink", icons.ExternalLink}, {"Eye", icons.Eye},
	{"EyeOff", icons.EyeOff}, {"File", icons.File}, {"FilePlus", icons.FilePlus}, {"Filter", icons.Filter},
	{"FirstPage", icons.FirstPage}, {"Flag", icons.Flag}, {"Folder", icons.Folder}, {"FolderOpen", icons.FolderOpen},
	{"FolderPlus", icons.FolderPlus}, {"Globe", icons.Globe}, {"Grid", icons.Grid}, {"HardDrive", icons.HardDrive},
	{"Hash", icons.Hash}, {"Heart", icons.Heart}, {"Help", icons.Help}, {"Home", icons.Home}, {"Image", icons.Image},
	{"Info", icons.Info}, {"Key", icons.Key}, {"LastPage", icons.LastPage}, {"Layers", icons.Layers},
	{"Link", icons.Link}, {"List", icons.List}, {"Lock", icons.Lock}, {"LogIn", icons.LogIn}, {"LogOut", icons.LogOut},
	{"Mail", icons.Mail}, {"MapPin", icons.MapPin}, {"Maximize", icons.Maximize}, {"Menu", icons.Menu},
	{"Message", icons.Message}, {"Minus", icons.Minus}, {"Money", icons.Money}, {"Monitor", icons.Monitor},
	{"Moon", icons.Moon}, {"MoreHorizontal", icons.MoreHorizontal}, {"MoreVertical", icons.MoreVertical},
	{"Network", icons.Network}, {"Package", icons.Package}, {"Paperclip", icons.Paperclip}, {"Pause", icons.Pause},
	{"Pencil", icons.Pencil}, {"Percent", icons.Percent}, {"Phone", icons.Phone}, {"Play", icons.Play},
	{"Plus", icons.Plus}, {"Power", icons.Power}, {"Printer", icons.Printer}, {"Receipt", icons.Receipt},
	{"Redo", icons.Redo}, {"Refresh", icons.Refresh}, {"Save", icons.Save}, {"Search", icons.Search},
	{"Send", icons.Send}, {"Server", icons.Server}, {"Settings", icons.Settings}, {"Share", icons.Share},
	{"Shield", icons.Shield}, {"ShieldCheck", icons.ShieldCheck}, {"Smartphone", icons.Smartphone},
	{"Star", icons.Star}, {"Stop", icons.Stop}, {"Sun", icons.Sun}, {"Table", icons.Table}, {"Tag", icons.Tag},
	{"Terminal", icons.Terminal}, {"Tool", icons.Tool}, {"Trash", icons.Trash}, {"Trend", icons.Trend},
	{"Truck", icons.Truck}, {"Undo", icons.Undo}, {"Unlock", icons.Unlock}, {"Upload", icons.Upload},
	{"User", icons.User}, {"UserPlus", icons.UserPlus}, {"Users", icons.Users}, {"Wallet", icons.Wallet},
	{"Warning", icons.Warning}, {"Wifi", icons.Wifi},
}

// iconsSized draws an icon at a font size and in a color of the theme.
func iconsSized(icon core.Component, size, color string) ui.Component {
	box := html.Span(icon).Style("font-size", size).Style("line-height", "1")
	if color != "" {
		box.Style("color", color)
	}
	return box
}

func iconsGallery() ui.Component {
	cells := make([]ui.Component, len(iconsAll))
	for i, icon := range iconsAll {
		cells[i] = ui.VBox(
			iconsSized(icon.draw(), "24px", ""),
			ui.Text(icon.name),
		).Gap(6).Align(ui.AlignCenter).Attr("data-icon", icon.name)
	}
	return ui.Grid(cells...).Columns(2).SM(ui.Columns(3)).MD(ui.Columns(4)).Gap(16)
}

type iconsState struct{ name, size, color string }

var iconsColors = map[string]string{
	"Text":    "",
	"Primary": "var(--sopro-primary-text)",
	"Success": "var(--sopro-success)",
	"Warning": "var(--sopro-warning)",
	"Danger":  "var(--sopro-danger)",
	"Muted":   "var(--sopro-muted)",
}

func iconsPlayground() ui.Component {
	k := newKnobs()
	names := []string{"Bell"}
	for _, icon := range iconsAll {
		if icon.name != "Bell" {
			names = append(names, icon.name)
		}
	}
	name := k.pick("Icon", names...)
	size := k.pick("Size", "32px", "16px", "24px", "48px", "64px")
	color := k.pick("Color", "Text", "Primary", "Success", "Warning", "Danger", "Muted")
	return section("Playground",
		playground("icons-play", k,
			func() iconsState { return iconsState{name.Get(), size.Get(), color.Get()} },
			func(s iconsState) ui.Component {
				for _, icon := range iconsAll {
					if icon.name == s.name {
						return iconsSized(icon.draw(), s.size, iconsColors[s.color])
					}
				}
				return ui.Box()
			},
			func(s iconsState) string {
				return lines(
					"html.Span(icons."+s.name+"()).",
					`    Style("font-size", "`+s.size+`")`+when(s.color != "Text", "."),
					when(s.color != "Text", `    Style("color", "`+iconsColors[s.color]+`")`),
				)
			}),
	)
}

func iconsPage() ui.Component {
	return component("Icons", "The icons of the library, and how to draw your own.",
		section("Basic usage",
			example(
				ui.HBox(icons.Bell(), ui.Text("Notifications")).Gap(8).Align(ui.AlignCenter),
				imported(`
ui.HBox(icons.Bell(), ui.Text("Notifications")).Gap(8).Align(ui.AlignCenter)`, "ui", "ui/icons")),
			prose("Each icon is a function of `ui/icons`, so only the ones an application uses are in its binary."),
		),
		section("Every icon",
			example(iconsGallery(),
				imported(`
icons.Activity()
icons.Archive()
icons.ArrowDown()
icons.ArrowLeft()
icons.ArrowRight()
icons.ArrowUp()
icons.Ban()
icons.Bell()
icons.Bolt()
icons.Book()
icons.Bookmark()
icons.Briefcase()
icons.Building()
icons.Calendar()
icons.Camera()
icons.Cart()
icons.Chart()
icons.Check()
icons.CheckCircle()
icons.ChevronDown()
icons.ChevronLeft()
icons.ChevronRight()
icons.ChevronUp()
icons.Clock()
icons.Close()
icons.CloseCircle()
icons.Cloud()
icons.Code()
icons.Columns()
icons.Copy()
icons.CreditCard()
icons.Database()
icons.Download()
icons.Drop()
icons.ExternalLink()
icons.Eye()
icons.EyeOff()
icons.File()
icons.FilePlus()
icons.Filter()
icons.FirstPage()
icons.Flag()
icons.Folder()
icons.FolderOpen()
icons.FolderPlus()
icons.Globe()
icons.Grid()
icons.HardDrive()
icons.Hash()
icons.Heart()
icons.Help()
icons.Home()
icons.Image()
icons.Info()
icons.Key()
icons.LastPage()
icons.Layers()
icons.Link()
icons.List()
icons.Lock()
icons.LogIn()
icons.LogOut()
icons.Mail()
icons.MapPin()
icons.Maximize()
icons.Menu()
icons.Message()
icons.Minus()
icons.Money()
icons.Monitor()
icons.Moon()
icons.MoreHorizontal()
icons.MoreVertical()
icons.Network()
icons.Package()
icons.Paperclip()
icons.Pause()
icons.Pencil()
icons.Percent()
icons.Phone()
icons.Play()
icons.Plus()
icons.Power()
icons.Printer()
icons.Receipt()
icons.Redo()
icons.Refresh()
icons.Save()
icons.Search()
icons.Send()
icons.Server()
icons.Settings()
icons.Share()
icons.Shield()
icons.ShieldCheck()
icons.Smartphone()
icons.Star()
icons.Stop()
icons.Sun()
icons.Table()
icons.Tag()
icons.Terminal()
icons.Tool()
icons.Trash()
icons.Trend()
icons.Truck()
icons.Undo()
icons.Unlock()
icons.Upload()
icons.User()
icons.UserPlus()
icons.Users()
icons.Wallet()
icons.Warning()
icons.Wifi()`, "ui/icons")),
		),
		section("Sizes",
			example(
				ui.HBox(
					iconsSized(icons.Home(), "14px", ""), iconsSized(icons.Home(), "20px", ""),
					iconsSized(icons.Home(), "32px", ""), iconsSized(icons.Home(), "48px", ""),
				).Gap(16).Align(ui.AlignCenter).Wrap(),
				imported(`
html.Span(icons.Home()).Style("font-size", "14px")
html.Span(icons.Home()).Style("font-size", "20px")
html.Span(icons.Home()).Style("font-size", "32px")
html.Span(icons.Home()).Style("font-size", "48px")`, "html", "ui/icons")),
			prose("An icon is as large as the font around it asks: 1.3 times the size of the text."),
		),
		section("Colors",
			example(
				ui.HBox(
					iconsSized(icons.Check(), "24px", "var(--sopro-success)"),
					iconsSized(icons.Bell(), "24px", "var(--sopro-warning)"),
					iconsSized(icons.Trash(), "24px", "var(--sopro-danger)"),
					iconsSized(icons.User(), "24px", "var(--sopro-primary-text)"),
					iconsSized(icons.File(), "24px", "var(--sopro-muted)"),
				).Gap(16).Wrap(),
				imported(`
html.Span(icons.Check()).Style("color", "var(--sopro-success)")
html.Span(icons.Bell()).Style("color", "var(--sopro-warning)")
html.Span(icons.Trash()).Style("color", "var(--sopro-danger)")
html.Span(icons.User()).Style("color", "var(--sopro-primary-text)")
html.Span(icons.File()).Style("color", "var(--sopro-muted)")`, "html", "ui/icons")),
			prose("An icon takes the color of the text around it."),
		),
		section("In controls",
			example(
				ui.HBox(
					ui.Button("Add").Variant(ui.Primary).Icon(icons.Plus()),
					ui.IconButton(icons.Pencil()).Label("Edit"),
					ui.IconButton(icons.Trash()).Label("Delete").Variant(ui.Ghost),
					ui.Chip("Users").Icon(icons.Users()),
				).Gap(8).Wrap().Align(ui.AlignCenter),
				imported(`
ui.Button("Add").Variant(ui.Primary).Icon(icons.Plus())
ui.IconButton(icons.Pencil()).Label("Edit")
ui.IconButton(icons.Trash()).Label("Delete").Variant(ui.Ghost)
ui.Chip("Users").Icon(icons.Users())`, "ui", "ui/icons")),
		),
		section("Your own icons",
			example(
				ui.HBox(
					iconsSized(icons.Icon("M12 3l9 9-9 9-9-9z"), "32px", ""),
					iconsSized(icons.Icon("M4 12h16", "M14 6l6 6-6 6"), "32px", ""),
				).Gap(16),
				imported(`
func Diamond() core.Component { return icons.Icon("M12 3l9 9-9 9-9-9z") }
func ArrowEnd() core.Component { return icons.Icon("M4 12h16", "M14 6l6 6-6 6") }`, "core", "ui/icons")),
			prose("`Icon` takes SVG path data drawn in a box of 24 by 24, with a stroke of 2 and no fill."),
		),
		iconsPlayground(),
		section("Properties and methods", api("Icon")),
		section("Keyboard and accessibility",
			prose("Icons are hidden from screen readers. The control that holds only an icon needs a name: `Label` on an `IconButton`."),
		),
		section("Related components", related("button", "chip", "badge")),
	)
}
