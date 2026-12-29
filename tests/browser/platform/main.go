//go:build js && wasm

// Command platform is the application of a browser test: what depends on the
// browser and has no place in an example, one line on the page for each.
package main

import (
	"strconv"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type row struct {
	ID   int
	Tags []string
}

func main() {
	api := client.New("/api")
	told := reactive.NewSignal("")
	api.OnRequest = func(req *dom.Request) { req.Headers = append(req.Headers, [2]string{"X-From", "platform"}) }
	api.OnResponse = func(status int, h client.Headers) { told.Set(strconv.Itoa(status) + " " + h.Get("X-Left")) }

	line := func(id string, v reactive.Value[string]) ui.Component {
		return html.P(html.TextOf(v)).Attr("data-testid", id)
	}
	events, state := reactive.NewSignal(""), reactive.NewSignal("")
	fields, text, legacy, bytes := reactive.NewSignal(""), reactive.NewSignal(""), reactive.NewSignal(""), reactive.NewSignal("")
	copied, cookie := reactive.NewSignal(""), reactive.NewSignal("")
	rows := reactive.NewSignalFunc([]row{{1, []string{"a"}}, {2, nil}}, nil)

	open := func() {
		stream := client.Events(api, "/live", func(e client.Event) {
			events.Set(events.Get() + e.Name + ":" + e.Data + ":" + e.ID + "|")
		})
		reactive.NewEffect(nil, func() { state.Set(strconv.Itoa(int(stream.State().Get()))) }, stream.State())
	}
	pick := html.Input("file").Attr("data-testid", "file").Attr("aria-label", "File").On("change", func(e dom.Event) {
		file := e.Files()[0]
		file.Text(func(s string, err error) {
			if err == dom.ErrEncoding {
				s = "not utf-8"
			}
			text.Set(s)
		})
		file.TextAs("windows-1252", func(s string, err error) { legacy.Set(s) })
		file.Bytes(func(data []byte, err error) {
			bytes.Set(strconv.Itoa(len(data)) + " " + strconv.Itoa(int(data[len(data)-1])))
		})
	})
	unix, _ := ui.ParseTime("2026-03-01")
	core.Mount(dom.Body(), ui.VBox(
		ui.Button("Open").Attr("data-testid", "open").OnClick(open),
		ui.Button("Send").Attr("data-testid", "send").OnClick(func() {
			api.Do("POST", "/refused", nil, func(err error) {
				if se, ok := err.(*client.StatusError); ok {
					fields.Set(se.Message + " " + se.FieldErrors()["email"])
				}
			})
		}),
		ui.Button("Copy").Attr("data-testid", "copy").OnClick(func() {
			dom.CopyText("a\nb", func(ok bool) { copied.Set(strconv.FormatBool(ok)) })
		}),
		ui.Button("Cookie").Attr("data-testid", "read-cookie").OnClick(func() {
			v, _ := dom.Cookie("XSRF-TOKEN")
			cookie.Set(v)
		}),
		ui.Button("Change").Attr("data-testid", "change").OnClick(func() { rows.Set([]row{{1, []string{"a", "b"}}, {2, nil}}) }),
		pick,
		line("events", events), line("state", state), line("fields", fields), line("told", told),
		line("text", text), line("legacy", legacy), line("bytes", bytes), line("copied", copied), line("cookie", cookie),
		html.P(html.Text(ui.FormatDateTime(unix)+" "+ui.FormatNumber(1234.5, 2))).Attr("data-testid", "formats"),
		ui.Box(ui.VirtualRows(ui.DataGridFunc(rows, func(r row) int { return r.ID },
			func(a, b row) bool { return a.ID == b.ID && len(a.Tags) == len(b.Tags) },
			ui.GridColumn[row]{Title: "Tags", Cell: func(r row) ui.Component { return ui.Text(strconv.Itoa(len(r.Tags))) }},
		).Caption("Rows"), 32, ui.Px(120))).Attr("data-testid", "grid"),
	))
	select {}
}
