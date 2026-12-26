//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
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
						return ui.Text(ui.FileSize(int64(d.Size))).Class("ref-num")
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
		files := ui.NewFiles()
		failure := reactive.NewSignal("")
		sending := reactive.NewSignalFunc[*client.Transfer](nil, nil)
		ctx.OnCleanup(func() {
			if up := sending.Get(); up != nil {
				up.Cancel()
			}
		})
		reactive.NewEffect(sc, func() { failure.Set("") }, files) // another choice, another try
		idle := reactive.NewComputed(sc, func() bool { return sending.Get() == nil }, sending)
		ready := reactive.NewComputed(sc, func() bool { return len(files.Get()) > 0 && sending.Get() == nil }, files, sending)

		send := func() {
			file := files.Get()[0]
			failure.Set("")
			sending.Set(client.UploadTo(api, "/files", file, func(d Document, err error) {
				sending.Set(nil)
				if err != nil {
					failure.Set("Could not send " + file.Name() + ": " + err.Error())
					return
				}
				files.Clear()
				sent(d)
			}).Field("kind", "other"))
		}

		return ui.Card(
			ui.FileUpload(files).Label("File to send").Help("One file, up to 2 MB").
				Disabled(not(ctx, idle)).Class("ref-upload"),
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
