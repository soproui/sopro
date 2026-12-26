//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
	"github.com/soproui/sopro/ui/admin"
	"github.com/soproui/sopro/ui/icons"
)

// filesPage sends files to the server and gets them back. Both go through
// the client, so they carry what every other request carries: the header
// the API asks for, the handling of an expired session and the timeout.
func filesPage() ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		list := client.NewResource(sc, func(done func(Documents, error)) func() {
			return client.Get(api, "/files", done)
		})
		items := reactive.NewComputedFunc(sc, func() []Document { return list.Data().Get().Items }, nil, list.Data())

		return ui.VBox(
			admin.PageHeader("Files").Description("Sent with progress and a way to give up; downloaded with the session, not by a public link."),
			sendFile(func(d Document) {
				list.Set(Documents{Items: append(list.Data().Get().Items, d)})
				toasts.Success(d.Name + " was sent")
			}),
			loaded(list, "the files", "", func(Documents) ui.Component {
				return ui.Box(ui.Table(items, func(d Document) string { return strconv.Itoa(d.ID) },
					ui.Column[Document]{Title: "Name", Cell: func(d Document) ui.Component { return ui.Text(d.Name) }},
					ui.Column[Document]{Title: "Size", End: true, Cell: func(d Document) ui.Component {
						return ui.Text(fileSize(d.Size)).Class("ref-num")
					}},
					ui.Column[Document]{Title: "", End: true, Cell: func(d Document) ui.Component {
						return ui.Button("Download").Size(ui.Small).Label("Download " + d.Name).Attr(testID("download")).
							OnClick(func() {
								// Short enough to finish or fail on its own: nothing to cancel.
								client.Download(api, "/files/"+strconv.Itoa(d.ID), d.Name, func(err error) {
									if err != nil {
										toasts.Error("Could not download " + d.Name + ": " + err.Error())
									}
								})
							})
					}},
				).Caption("Files").Class("files-table").
					Empty(ui.EmptyState("No files", "Send the first one above."))).Class("ref-scroll")
			}),
		).Gap(24)
	})
}

// sendFile is the card that sends one file at a time. Choosing a file sends
// nothing: the user sees what was chosen and asks for it.
func sendFile(sent func(Document)) ui.Component {
	return core.Func(func(ctx *core.Context) ui.Component {
		sc := ctx.Scope()
		var chosen dom.File
		var input dom.Node
		name := reactive.NewSignal("") // of the chosen file; empty when there is none
		failure := reactive.NewSignal("")
		sending := reactive.NewSignalFunc[*client.Transfer](nil, nil)
		ctx.OnCleanup(func() {
			if up := sending.Get(); up != nil {
				up.Cancel()
			}
		})
		idle := reactive.NewComputed(sc, func() bool { return sending.Get() == nil }, sending)
		ready := reactive.NewComputed(sc, func() bool { return name.Get() != "" && sending.Get() == nil }, name, sending)

		send := func() {
			failure.Set("")
			sending.Set(client.UploadTo(api, "/files", chosen, func(d Document, err error) {
				sending.Set(nil)
				if err != nil {
					failure.Set("Could not send " + chosen.Name() + ": " + err.Error())
					return
				}
				name.Set("")
				input.SetProp("value", "") // the same file can be chosen again
				sent(d)
			}).Field("kind", "other"))
		}

		return ui.Card(
			html.Label(
				ui.Text("File to send").Bold(),
				html.Input("file").Attr(testID("file")).BindBoolProp("disabled", not(ctx, idle)).
					Use(func(_ *core.Context, n dom.Node) { input = n }).
					On("change", func(e dom.Event) {
						failure.Set("")
						if files := e.Files(); len(files) > 0 {
							chosen = files[0]
							name.Set(chosen.Name() + " · " + fileSize(int(chosen.Size())))
						} else {
							name.Set("")
						}
					}),
			).Class("sopro-v", "ref-file"),
			ui.TextValue(name).Muted().Attr(testID("file-chosen")),
			core.Switch(sending, func(up *client.Transfer) ui.Component {
				if up == nil {
					return nil
				}
				return ui.HBox(
					ui.Box(ui.ProgressBar(up.Progress()).Label("Sending the file")).Grow(1),
					ui.TextFunc(up.Progress(), func(p int) string { return strconv.Itoa(p) + "%" }).
						Class("ref-num").Attr(testID("file-progress")),
				).Gap(12).Align(ui.AlignCenter)
			}),
			core.If(reactive.NewComputed(sc, func() bool { return failure.Get() != "" }, failure),
				ui.Alert(ui.Danger, ui.TextValue(failure)).Attr(testID("file-error")), nil),
			ui.HBox(
				ui.Button("Send").Variant(ui.Primary).Icon(icons.File()).Disabled(not(ctx, ready)).
					Attr(testID("file-send")).OnClick(send),
				ui.Button("Cancel").Disabled(idle).Attr(testID("file-cancel")).OnClick(func() {
					if up := sending.Get(); up != nil {
						up.Cancel() // done is not called after this
						sending.Set(nil)
					}
				}),
			).Gap(8).Wrap(),
		).Class("sopro-v").Gap(12)
	})
}

// fileSize writes a number of bytes the way file managers do.
func fileSize(n int) string {
	switch {
	case n < 1024:
		return strconv.Itoa(n) + " B"
	case n < 1024*1024:
		return strconv.Itoa((n+512)/1024) + " KB"
	}
	tenths := (n*10 + 512*1024) / (1024 * 1024)
	return strconv.Itoa(tenths/10) + "." + strconv.Itoa(tenths%10) + " MB"
}
