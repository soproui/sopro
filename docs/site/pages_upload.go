//go:build js && wasm

package main

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

type uploadState struct{ multiple, limit, images, previews, disabled bool }

func uploadPage() ui.Component {
	k := newKnobs()
	multiple := k.flag("Multiple", true)
	limit := k.flag("MaxSize 1 MB", true)
	images := k.flag("Accept images only", false)
	previews := k.flag("Previews", true)
	disabled := k.flag("Disabled", false)
	read := func() uploadState {
		return uploadState{multiple.Get(), limit.Get(), images.Get(), previews.Get(), disabled.Get()}
	}

	render := func(s uploadState) ui.Component {
		return core.Func(func(ctx *core.Context) ui.Component {
			files := ui.NewFiles()
			up := ui.FileUpload(files).Label("Attachments")
			if s.multiple {
				up.Multiple()
			}
			if s.limit {
				up.MaxSize(1 << 20).Help("Up to 1 MB each")
			}
			if s.images {
				up.Accept("image/*")
			}
			if s.previews {
				up.Previews()
			}
			if s.disabled {
				up.Disabled(reactive.NewSignal(true))
			}
			none := reactive.NewComputed(ctx.Scope(), func() bool { return len(files.Get()) == 0 }, files)
			summary := reactive.NewComputed(ctx.Scope(), func() string {
				var total int64
				for _, f := range files.Get() {
					total += f.Size()
				}
				return strconv.Itoa(len(files.Get())) + " chosen, " + ui.FileSize(total)
			}, files)
			return ui.VBox(
				up,
				ui.HBox(
					// Here the application would send them, one request each.
					ui.Button("Send").Variant(ui.Primary).Disabled(none).Attr("data-testid", "upload-send").OnClick(files.Clear),
					ui.TextValue(summary).Muted().Attr("data-testid", "upload-summary"),
				).Gap(12).Align(ui.AlignCenter).Wrap(),
			).Gap(12).MaxWidth(ui.Px(420))
		})
	}
	source := func(s uploadState) string {
		src := "files := ui.NewFiles()\n\nui.FileUpload(files).Label(\"Attachments\")"
		if s.multiple {
			src += ".\n    Multiple()"
		}
		if s.limit {
			src += ".\n    MaxSize(1 << 20).Help(\"Up to 1 MB each\")"
		}
		if s.images {
			src += ".\n    Accept(\"image/*\")"
		}
		if s.previews {
			src += ".\n    Previews()"
		}
		if s.disabled {
			src += ".\n    Disabled(sending)"
		}
		return src + `

// Nothing is sent until the application sends it.
ui.Button("Send").OnClick(func() {
    for _, file := range files.Get() {
        client.Upload(api, "/attachments", file, done)
    }
})`
	}

	basic := ui.NewFiles()
	return component("FileUpload",
		"An area to choose files, by clicking, with the keyboard or by dropping them, and the list of what was chosen.",
		section("Basic usage",
			example(
				ui.Box(ui.FileUpload(basic).Label("Contract")).MaxWidth(ui.Px(420)),
				`
import "github.com/soproui/sopro/ui"

files := ui.NewFiles()

ui.FileUpload(files).Label("Contract")`),
		),
		section("Example",
			playground("upload-demo", k, read, render, source),
			prose("`FileUpload` fills a list and sends nothing. The user sees what was chosen, takes out what was a mistake, and the application sends the files when asked, with `client.Upload`: see Data and JSON. In this example Send only empties the list, because this site has no server."),
			prose("The area is a label over a file input of the browser, so it opens the chooser of the system on a click, on Enter or on Space, and a phone offers its camera and its files. A file that is too large or of another type is left out and the reason is shown under the list, where a screen reader announces it."),
		),
		section("The list",
			code(`
files := ui.NewFiles()

files.Get()     // []dom.File, in the order they were chosen
files.Remove(0) // what the button of a file does
files.Clear()   // as after they were sent

// Files is a reactive value: it can be a dependency.
none := reactive.NewComputed(sc, func() bool { return len(files.Get()) == 0 }, files)`),
			prose("Each `dom.File` has `Name()`, `Size()` and `Type()`. Its content stays with the browser until the application sends it or reads it:"),
			code(`
file.Text(func(text string, err error) {
    if err == dom.ErrEncoding { // not UTF-8: a file of an older spreadsheet
        file.TextAs("windows-1252", load)
        return
    }
    load(text, err)
})
cancel := file.Bytes(func(data []byte, err error) { })
cancel() // another file was chosen before this one was read`),
		),
		uploadSections(),
		section("Properties and methods",
			api("FileUpload FileUploadEl NewFiles Files FileSize",
				prop{"Label(text)", "The visible label. Every control needs one."},
				prop{"Help(text)", "A hint inside the area, such as the types and the size accepted."},
				prop{"Prompt(text)", "What the area says. Default: the locale's."},
				prop{"Accept(types...)", "Extensions (\".pdf\"), MIME types or families (\"image/*\"). Checked for dropped files too."},
				prop{"Multiple()", "Several files. Without it a new choice takes the place of the old."},
				prop{"MaxSize(bytes)", "Leaves out larger files and says so."},
				prop{"Previews()", "A small picture beside each image."},
				prop{"Disabled(value)", "Stops choosing and removing, as while sending."},
			),
			note(ui.Warning, "Accept and MaxSize help the user and prove nothing: a request can be made without this page. The server checks the size and what the file really is."),
		),
		uploadKeys(),
		section("Related components", related("input", "fieldset")),
	)
}
