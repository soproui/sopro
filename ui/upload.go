package ui

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// Files is the list of files a user chose in a FileUpload. It is a reactive
// value: Get returns the files, and it can be the dependency of an effect
// or of a computed value.
//
// The list is all a FileUpload fills. Sending is the application's, when
// the user asks for it:
//
//	files := ui.NewFiles()
//	ui.FileUpload(files).Label("Attachments").Multiple()
//	ui.Button("Send").OnClick(func() {
//	    for _, file := range files.Get() {
//	        client.Upload(api, "/attachments", file, done)
//	    }
//	})
type Files struct {
	items    []fileItem
	nextID   int
	changed  *reactive.Signal[int]
	rejected *reactive.Signal[[]string]
}

type fileItem struct {
	id   int
	file dom.File
	url  string // of its preview, while a FileUpload shows one
}

// release gives back the addresses of the previews of items.
func release(items []fileItem) {
	for i := range items {
		if items[i].url != "" {
			dom.RevokeURL(items[i].url)
			items[i].url = ""
		}
	}
}

// NewFiles returns an empty list of files.
func NewFiles() *Files {
	return &Files{changed: reactive.NewSignal(0), rejected: reactive.NewSignalFunc[[]string](nil, nil)}
}

// Get returns the files, in the order they were chosen.
func (f *Files) Get() []dom.File {
	files := make([]dom.File, len(f.items))
	for i, item := range f.items {
		files[i] = item.file
	}
	return files
}

// Subscribe implements reactive.Source.
func (f *Files) Subscribe(notify func()) (cancel func()) { return f.changed.Subscribe(notify) }

// Remove takes the file at position i out of the list.
func (f *Files) Remove(i int) {
	if i >= 0 && i < len(f.items) {
		release(f.items[i : i+1])
		f.items = append(f.items[:i:i], f.items[i+1:]...)
		f.touch()
	}
}

// Clear empties the list, as after the files were sent.
func (f *Files) Clear() {
	if len(f.items) > 0 || len(f.rejected.Get()) > 0 {
		release(f.items)
		f.items = nil
		f.rejected.Set(nil)
		f.touch()
	}
}

func (f *Files) touch() { f.changed.Set(f.changed.Get() + 1) }

// FileUploadEl is a FileUpload being configured.
type FileUploadEl struct {
	files    *Files
	label    string
	help     string
	prompt   string
	accept   []string
	multiple bool
	previews bool
	maxSize  int64
	disabled reactive.Value[bool]
	classes  []string
}

// FileUpload returns an area where the user chooses files, by clicking, with
// the keyboard or by dropping them on it, and the list of the files chosen,
// each with a button to take it out. It sends nothing: the files go to
// files, for the application to send.
//
//	ui.FileUpload(files).Label("Contract").Accept(".pdf").MaxSize(2 << 20)
//
// A file that is too large or of another type is left out, and the reason
// is shown under the list.
func FileUpload(files *Files) *FileUploadEl { return &FileUploadEl{files: files} }

// Label sets the visible label. Every control needs one.
func (u *FileUploadEl) Label(text string) *FileUploadEl { u.label = text; return u }

// Help sets a hint shown inside the area, such as "PDF, up to 2 MB".
func (u *FileUploadEl) Help(text string) *FileUploadEl { u.help = text; return u }

// Prompt sets what the area says (default: the locale's, "Choose a file or
// drop it here").
func (u *FileUploadEl) Prompt(text string) *FileUploadEl { u.prompt = text; return u }

// Accept limits the files to some types, written as for the accept
// attribute of an input: an extension (".pdf"), a MIME type
// ("application/pdf") or a family of them ("image/*"). It is a help to the
// user, not a check: the server decides what a file is.
func (u *FileUploadEl) Accept(types ...string) *FileUploadEl {
	u.accept = append(u.accept, types...)
	return u
}

// Multiple lets the list hold several files. Without it, a new choice
// takes the place of the one before.
func (u *FileUploadEl) Multiple() *FileUploadEl { u.multiple = true; return u }

// MaxSize leaves out files larger than bytes.
func (u *FileUploadEl) MaxSize(bytes int64) *FileUploadEl { u.maxSize = bytes; return u }

// Previews shows a small picture beside each file that is an image.
func (u *FileUploadEl) Previews() *FileUploadEl { u.previews = true; return u }

// Disabled stops the choosing and the removing while v is true, as while
// the files are being sent.
func (u *FileUploadEl) Disabled(v reactive.Value[bool]) *FileUploadEl { u.disabled = v; return u }

// Class adds CSS classes.
func (u *FileUploadEl) Class(names ...string) *FileUploadEl {
	u.classes = append(u.classes, names...)
	return u
}

// add puts the chosen files in the list, leaving out the ones the
// configuration refuses.
func (u *FileUploadEl) add(chosen []dom.File) {
	f := u.files
	var refused []string
	changed := false
	for _, file := range chosen {
		switch {
		case !acceptsFile(u.accept, file):
			refused = append(refused, locale.FileNotAccepted(file.Name()))
			continue
		case u.maxSize > 0 && file.Size() > u.maxSize:
			refused = append(refused, locale.FileTooLarge(file.Name(), FileSize(u.maxSize)))
			continue
		}
		if !u.multiple {
			release(f.items)
			f.items = nil
		}
		f.nextID++
		f.items = append(f.items, fileItem{id: f.nextID, file: file})
		changed = true
	}
	f.rejected.Set(refused)
	if changed {
		f.touch()
	}
}

func acceptsFile(types []string, file dom.File) bool {
	if len(types) == 0 {
		return true
	}
	name, typ := strings.ToLower(file.Name()), strings.ToLower(file.Type())
	for _, t := range types {
		t = strings.ToLower(strings.TrimSpace(t))
		switch {
		case strings.HasPrefix(t, "."):
			if strings.HasSuffix(name, t) {
				return true
			}
		case strings.HasSuffix(t, "/*"):
			if strings.HasPrefix(typ, t[:len(t)-1]) {
				return true
			}
		case t == typ:
			return true
		}
	}
	return false
}

// row is one file of the list.
func (u *FileUploadEl) row(i int, removed func()) Component {
	f := u.files
	item := &f.items[i]
	row := html.El("li").Class("sopro-upload-item")
	if u.previews && strings.HasPrefix(item.file.Type(), "image/") {
		// The address lives as long as the file is in the list, so that the
		// picture is not read again each time the list is built.
		if item.url == "" {
			item.url = item.file.URL()
		}
		row.Add(html.El("img").Attr("src", item.url).Attr("alt", "").Class("sopro-upload-preview"))
	}
	id := item.id
	remove := html.Button(icons.Close()).Attr("type", "button").Class("sopro-upload-remove").
		Attr("aria-label", locale.Remove(item.file.Name())).
		OnClick(func() {
			for i := range f.items {
				if f.items[i].id == id {
					f.Remove(i)
					break
				}
			}
			removed() // the button is gone: focus stays in the control
		})
	if u.disabled != nil {
		remove.BindBoolProp("disabled", u.disabled)
	}
	return row.Add(
		html.Span(html.Text(item.file.Name())).Class("sopro-upload-name"),
		html.Span(html.Text(FileSize(item.file.Size()))).Class("sopro-upload-size"),
		remove,
	)
}

// Mount implements Component.
//
//go:noinline
func (u *FileUploadEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	f := u.files
	id := NewID("sopro-upload")
	prompt := u.prompt
	if prompt == "" {
		prompt = locale.ChooseFiles
	}
	off := func() bool { return u.disabled != nil && u.disabled.Get() }
	// The list may outlive this control; the pictures it made do not.
	ctx.OnCleanup(func() { release(f.items) })

	input := html.Input("file").Attr("id", id).Class("sopro-upload-input").
		Attr("aria-labelledby", id+"-label "+id+"-prompt").Attr("aria-describedby", id+"-problems")
	if len(u.accept) > 0 {
		input.Attr("accept", strings.Join(u.accept, ","))
	}
	if u.multiple {
		input.Attr("multiple", "")
	}
	var control dom.Node
	input.Use(func(_ *core.Context, n dom.Node) { control = n })
	input.On("change", func(e dom.Event) {
		u.add(e.Files())
		control.SetProp("value", "") // so that the same file can be chosen again
	})

	zone := html.Label(icons.File(), input, html.Span(html.Text(prompt)).Attr("id", id+"-prompt")).
		Attr("for", id).Class("sopro-upload-zone")
	if u.help != "" {
		zone.Add(html.Span(html.Text(u.help)).Class("sopro-help"))
	}
	var area dom.Node
	zone.Use(func(_ *core.Context, n dom.Node) { area = n })
	// Without these two the browser opens a dropped file in place of the page.
	zone.On("dragover", func(e dom.Event) {
		e.PreventDefault()
		area.ToggleClass("is-over", !off())
	})
	zone.On("dragleave", func(dom.Event) { area.ToggleClass("is-over", false) })
	zone.On("drop", func(e dom.Event) {
		e.PreventDefault()
		area.ToggleClass("is-over", false)
		if !off() {
			u.add(e.Files())
		}
	})
	if u.disabled != nil {
		input.BindBoolProp("disabled", u.disabled)
		zone.BindClass("is-disabled", u.disabled)
	}

	// The list is short and changes by a user's hand: it is built again whole.
	list := core.Switch[int](f.changed, func(int) Component {
		rows := html.El("ul").Class("sopro-upload-list")
		for i := range f.items {
			rows.Add(u.row(i, func() { control.Focus() }))
		}
		return rows
	})

	// One per line: the style of the list keeps the line breaks.
	problems := html.Div(html.TextOf(reactive.NewComputed(sc, func() string {
		return strings.Join(f.rejected.Get(), "\n")
	}, f.rejected))).Attr("id", id+"-problems").Attr("role", "alert").Class("sopro-field-error", "sopro-upload-problems")

	el := html.Div().Class("sopro-field", "sopro-upload").Class(u.classes...)
	if u.label != "" {
		el.Add(html.Span(html.Text(u.label)).Attr("id", id+"-label").Class("sopro-label"))
	}
	return el.Add(zone, list, problems).Mount(ctx)
}

// FileSize writes a number of bytes as file managers do: "512 B",
// "300 KB", "1.5 MB", with the decimal mark of the locale.
func FileSize(bytes int64) string {
	units := [...]string{"KB", "MB", "GB", "TB"}
	if bytes < 1024 {
		return strconv.FormatInt(bytes, 10) + " B"
	}
	unit, scale := 0, int64(1024)
	for unit < len(units)-1 && bytes >= scale*1024 {
		unit, scale = unit+1, scale*1024
	}
	tenths := (bytes*10 + scale/2) / scale
	text := strconv.FormatInt(tenths/10, 10)
	if unit > 0 && tenths%10 != 0 && tenths < 1000 {
		text += locale.Decimal + strconv.FormatInt(tenths%10, 10)
	} else if unit == 0 {
		text = strconv.FormatInt((bytes+512)/1024, 10)
	}
	return text + " " + units[unit]
}
