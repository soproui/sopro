//go:build js && wasm

package main

import (
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/icons"
)

type file struct {
	ID                                  int
	Name, Share, Access, Size, Modified string
}

func files() []file {
	names := []string{"budget.xlsx", "plan.pdf", "stock.ods", "contract.pdf", "logo.svg", "notes.txt", "payroll.xlsx", "manual.pdf"}
	places := []string{"Accounting", "Projects", "Warehouse", "Public"}
	out := make([]file, 27)
	for i := range out {
		access := "Domain Users · read"
		if i%3 == 0 {
			access = "Accounting · change"
		}
		out[i] = file{i + 1, itoa(2026-i%3) + "-" + names[i%len(names)], places[i%len(places)], access,
			itoa(12+i*37%900) + " KB", "2026-12-" + twoDigits(1+i%27)}
	}
	return out
}

func filesPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		share := app.Query(sc, "share")
		all := files()
		form := ui.NewForm()
		search := ui.NewField(form, "search", "")
		page := reactive.NewSignal(1)
		size := reactive.NewSignal(10)

		found := reactive.NewComputedFunc(sc, func() []file {
			var out []file
			needle := strings.ToLower(search.Get())
			for _, f := range all {
				if (share.Get() == "" || f.Share == share.Get()) && strings.Contains(strings.ToLower(f.Name), needle) {
					out = append(out, f)
				}
			}
			return out
		}, nil, search, share)
		count := reactive.NewComputed(sc, func() int { return len(found.Get()) }, found)
		pages := reactive.NewComputed(sc, func() int { return max(1, (count.Get()+size.Get()-1)/size.Get()) }, count, size)
		reactive.NewEffect(sc, func() { page.Set(min(page.Get(), pages.Get())) }, pages)
		rows := reactive.NewComputedFunc(sc, func() []file {
			list := found.Get()
			from := min((page.Get()-1)*size.Get(), len(list))
			return list[from:min(from+size.Get(), len(list))]
		}, nil, found, page, size)

		return ui.VBox(
			heading("Files and permissions"),
			ui.HBox(
				ui.Input(search).Label("Filter by name"),
				core.Switch(share, func(name string) ui.Component {
					if name == "" {
						return ui.Box()
					}
					return ui.Chip(name).Icon(icons.Folder()).OnRemove(func() { share.Set("") })
				}),
			).Gap(12).Wrap().Align(ui.AlignEnd),
			ui.DataGrid(rows, func(f file) int { return f.ID },
				ui.GridColumn[file]{ID: "name", Title: "Name", Width: "240px", Cell: func(f file) ui.Component {
					return ui.HBox(icons.File(), ui.Text(f.Name)).Gap(8).Align(ui.AlignCenter)
				}},
				ui.GridColumn[file]{ID: "share", Title: "Share", Width: "150px", Cell: func(f file) ui.Component {
					return ui.Chip(f.Share).Icon(icons.Folder())
				}},
				ui.GridColumn[file]{ID: "access", Title: "Permission", Width: "220px", Cell: func(f file) ui.Component {
					return ui.Chip(f.Access).Icon(icons.Users()).Variant(ui.Info)
				}},
				ui.GridColumn[file]{ID: "size", Title: "Size", Width: "100px", End: true, Cell: func(f file) ui.Component { return ui.Text(f.Size) }},
				ui.GridColumn[file]{ID: "modified", Title: "Modified", Width: "130px", Cell: func(f file) ui.Component { return ui.Text(f.Modified) }},
			).Caption("Files").Cards().Empty(ui.EmptyState("No files", "Nothing matches the filter.")).
				Footer(ui.Pager(page, pages).Sizes(size, 10, 25, 50).Items(count, size)),
		).Gap(16)
	})
}

// twoDigits writes a day or a month of an ISO date.
func twoDigits(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}
