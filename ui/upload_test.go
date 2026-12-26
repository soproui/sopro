package ui_test

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func names(files *ui.Files) string {
	var out []string
	for _, f := range files.Get() {
		out = append(out, f.Name())
	}
	return strings.Join(out, " ")
}

func TestFileUpload(t *testing.T) {
	files := ui.NewFiles()
	busy := reactive.NewSignal(false)
	n := render(t, ui.FileUpload(files).Label("Attachments").Help("PDF or images, up to 1 KB").
		Accept(".pdf", "image/*").Multiple().MaxSize(1024).Previews().Disabled(busy))
	changes := 0
	reactive.NewEffect(nil, func() { changes++ }, files)

	input, zone := first(t, n, "sopro-upload-input"), first(t, n, "sopro-upload-zone")
	html := input.HTML()
	for _, want := range []string{`type="file"`, `accept=".pdf,image/*"`, `multiple=""`, `aria-labelledby="` + input.Attr("id") + `-label ` + input.Attr("id") + `-prompt"`} {
		if !strings.Contains(html, want) {
			t.Errorf("input lacks %s: %s", want, html)
		}
	}
	if zone.Attr("for") != input.Attr("id") || !strings.Contains(zone.Text(), "Choose a file or drop it here") ||
		!strings.Contains(zone.Text(), "PDF or images, up to 1 KB") || first(t, n, "sopro-label").Text() != "Attachments" {
		t.Fatalf("zone = %s", n.HTML())
	}

	// Choosing: what the configuration refuses is left out and explained.
	input.SetProp("value", `C:\fakepath\a.pdf`)
	input.Dispatch("change", dom.Event{TargetFiles: []dom.File{
		dom.NewFile("a.PDF", "application/pdf", "12345"),
		dom.NewFile("notes.txt", "text/plain", "x"),
		dom.NewFile("big.pdf", "application/pdf", strings.Repeat("x", 1025)),
		dom.NewFile("photo.png", "image/png", strings.Repeat("x", 1024)),
	}})
	if names(files) != "a.PDF photo.png" || changes != 2 {
		t.Fatalf("files = %q after %d changes", names(files), changes)
	}
	if input.Prop("value") != "" {
		t.Error("the input keeps the choice, so the same file could not be chosen again")
	}
	problems := first(t, n, "sopro-field-error")
	if problems.Attr("role") != "alert" || problems.Attr("id") != input.Attr("aria-describedby") ||
		problems.Text() != "notes.txt is not of an accepted type\nbig.pdf is larger than 1 KB" {
		t.Fatalf("problems = %s", problems.HTML())
	}
	rows := n.ByClass("sopro-upload-item")
	if len(rows) != 2 || first(t, rows[0], "sopro-upload-name").Text() != "a.PDF" || first(t, rows[0], "sopro-upload-size").Text() != "5 B" ||
		first(t, rows[1], "sopro-upload-size").Text() != "1 KB" {
		t.Fatalf("list = %s", first(t, n, "sopro-upload-list").HTML())
	}
	// Only the image has a picture, and its address is held while it shows.
	if len(rows[0].ByClass("sopro-upload-preview")) != 0 || first(t, rows[1], "sopro-upload-preview").Attr("src") != "blob:photo.png" || dom.LiveURLs() != 1 {
		t.Fatalf("previews: %s (%d addresses)", rows[1].HTML(), dom.LiveURLs())
	}

	// Dropping adds to the list, and the page is not replaced by the file.
	prevented := false
	zone.Dispatch("dragover", dom.Event{DefaultPrevented: &prevented})
	if !prevented || !zone.HasClass("is-over") {
		t.Fatal("dragging over the zone is not taken")
	}
	prevented = false
	zone.Dispatch("drop", dom.Event{DefaultPrevented: &prevented, TargetFiles: []dom.File{dom.NewFile("b.jpg", "image/jpeg", "jj")}})
	if !prevented || zone.HasClass("is-over") || names(files) != "a.PDF photo.png b.jpg" || problems.Text() != "" || dom.LiveURLs() != 2 {
		t.Fatalf("after the drop: files=%q problems=%q", names(files), problems.Text())
	}

	// Removing one: by its button, named after the file; focus stays in the control.
	remove := first(t, n.ByClass("sopro-upload-item")[1], "sopro-upload-remove")
	if remove.Attr("aria-label") != "Remove photo.png" || remove.Attr("type") != "button" {
		t.Fatalf("remove = %s", remove.HTML())
	}
	remove.Click()
	focused, _ := dom.ActiveElement()
	if names(files) != "a.PDF b.jpg" || len(n.ByClass("sopro-upload-item")) != 2 || dom.LiveURLs() != 1 || focused != input {
		t.Fatalf("after removing: files=%q addresses=%d", names(files), dom.LiveURLs())
	}

	// While disabled nothing gets in or out.
	busy.Set(true)
	zone.Dispatch("dragover", dom.Event{DefaultPrevented: &prevented})
	zone.Dispatch("drop", dom.Event{DefaultPrevented: &prevented, TargetFiles: []dom.File{dom.NewFile("c.pdf", "application/pdf", "c")}})
	if names(files) != "a.PDF b.jpg" || zone.HasClass("is-over") || !zone.HasClass("is-disabled") || !input.BoolProp("disabled") ||
		!first(t, n, "sopro-upload-remove").BoolProp("disabled") {
		t.Fatalf("disabled: files=%q zone=%s", names(files), zone.HTML())
	}
	busy.Set(false)

	// The application empties the list after sending.
	before := changes
	files.Clear()
	files.Clear()
	if len(files.Get()) != 0 || changes != before+1 || len(n.ByClass("sopro-upload-item")) != 0 || dom.LiveURLs() != 0 {
		t.Fatalf("after Clear: %d files, %d changes, %d addresses", len(files.Get()), changes-before, dom.LiveURLs())
	}
}

func TestFileUploadOfOneFile(t *testing.T) {
	ui.SetLocale(&ptbr.Locale)
	t.Cleanup(func() { ui.SetLocale(&ui.English) })
	files := ui.NewFiles()
	n := render(t, ui.FileUpload(files).Label("Contrato").Accept("application/pdf").MaxSize(3<<19).Previews())
	input := first(t, n, "sopro-upload-input")
	if strings.Contains(input.HTML(), "multiple") || !strings.Contains(first(t, n, "sopro-upload-zone").Text(), "Escolha um arquivo ou solte-o aqui") {
		t.Fatalf("input = %s", n.HTML())
	}
	pick := func(name, mime string, size int) {
		input.Dispatch("change", dom.Event{TargetFiles: []dom.File{dom.NewFile(name, mime, strings.Repeat("x", size))}})
	}
	pick("um.pdf", "application/pdf", 10)
	pick("dois.pdf", "application/pdf", 2048)
	if names(files) != "dois.pdf" || len(n.ByClass("sopro-upload-item")) != 1 {
		t.Fatalf("a new choice takes the place of the old: %q", names(files))
	}
	// A refused file leaves the one that was there.
	pick("foto.png", "image/png", 10)
	pick("grande.pdf", "application/pdf", 3<<19+1)
	if names(files) != "dois.pdf" || first(t, n, "sopro-field-error").Text() != "grande.pdf é maior que 1,5 MB" {
		t.Fatalf("files=%q problems=%q", names(files), first(t, n, "sopro-field-error").Text())
	}
	if first(t, n, "sopro-upload-remove").Attr("aria-label") != "Remover dois.pdf" {
		t.Fatal("the remove button is not named in the locale")
	}
	files.Remove(5) // out of range: nothing
	files.Remove(0)
	if len(files.Get()) != 0 || len(n.ByClass("sopro-upload-item")) != 0 {
		t.Fatal("Remove left the file")
	}
}

func TestFileSize(t *testing.T) {
	for bytes, want := range map[int64]string{
		0: "0 B", 1023: "1023 B", 1024: "1 KB", 300 * 1024: "300 KB", 1536: "2 KB",
		1 << 20: "1 MB", 3 << 19: "1.5 MB", 2 << 20: "2 MB", 250 << 20: "250 MB", 5 << 29: "2.5 GB",
	} {
		if got := ui.FileSize(bytes); got != want {
			t.Errorf("FileSize(%d) = %q, want %q", bytes, got, want)
		}
	}
}

func TestFileUploadGivesItsPreviewsBack(t *testing.T) {
	files := ui.NewFiles()
	show := reactive.NewSignal(true)
	n := render(t, core.If(show, ui.FileUpload(files).Label("Photo").Previews(), nil))
	pick := func(name string) {
		first(t, n, "sopro-upload-input").Dispatch("change", dom.Event{TargetFiles: []dom.File{dom.NewFile(name, "image/png", "x")}})
	}
	pick("a.png")
	pick("b.png") // takes the place of a.png, whose address goes
	if dom.LiveURLs() != 1 || first(t, n, "sopro-upload-preview").Attr("src") != "blob:b.png" {
		t.Fatalf("%d addresses held for one picture", dom.LiveURLs())
	}
	// The list outlives the control; what the control made does not.
	show.Set(false)
	if dom.LiveURLs() != 0 || len(files.Get()) != 1 {
		t.Fatalf("after the control left: %d addresses, %d files", dom.LiveURLs(), len(files.Get()))
	}
	show.Set(true)
	if dom.LiveURLs() != 1 {
		t.Fatalf("shown again: %d addresses", dom.LiveURLs())
	}
}
