package ui_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func logLines(from, to int) []ui.LogLine {
	var out []ui.LogLine
	for i := from; i <= to; i++ {
		out = append(out, ui.LogLine{Time: "10:00", Text: "line " + strconv.Itoa(i)})
	}
	return out
}

func logShown(n dom.Node) []string {
	var out []string
	for _, l := range n.ByClass("sopro-log-text") {
		out = append(out, l.Text())
	}
	return out
}

func logLast(n dom.Node) string {
	all := logShown(n)
	if len(all) == 0 {
		return ""
	}
	return all[len(all)-1]
}

func TestLogViewFollowsTheEnd(t *testing.T) {
	log := ui.NewLog(100)
	follow := reactive.NewSignal(true)
	n := render(t, ui.LogView(log).Label("Service").Follow(follow))
	box := first(t, n, "sopro-log-lines")
	box.SetExtent(400, 240) // ten lines
	log.Add(logLines(1, 50)...)
	dom.Advance(1)
	if box.ScrollTop() != 40*24 || logLast(n) != "line 50" || box.Attr("role") != "log" || box.Attr("aria-label") != "Service" {
		t.Fatalf("at the end: %d %q", box.ScrollTop(), logLast(n))
	}
	if len(logShown(n)) > 25 {
		t.Fatalf("only the lines in view exist: %d", len(logShown(n)))
	}

	box.SetScrollTop(240) // the reader goes up
	if follow.Get() || len(n.ByClass("sopro-log-end")) != 1 {
		t.Fatalf("still following: %v", follow.Get())
	}
	log.Add(logLines(51, 53)...)
	dom.Advance(1)
	if box.ScrollTop() != 240 || first(t, n, "sopro-log-end").Text() != "3 new lines" {
		t.Fatalf("stays: %d %q", box.ScrollTop(), first(t, n, "sopro-log-end").Text())
	}
	log.Add(logLines(54, 103)...) // the first three leave
	if box.ScrollTop() != 240-3*24 {
		t.Fatalf("what is read stays where it was: %d", box.ScrollTop())
	}

	first(t, n, "sopro-log-end").Click()
	dom.Advance(1)
	if !follow.Get() || box.ScrollTop() != 90*24 || logLast(n) != "line 103" || len(n.ByClass("sopro-log-end")) != 0 {
		t.Fatalf("back to the end: %v %d %q", follow.Get(), box.ScrollTop(), logLast(n))
	}
	log.Clear()
	dom.Advance(1)
	if len(logShown(n)) != 0 {
		t.Fatal("clear left lines")
	}
}

func TestLogViewSearchLevelsAndCopy(t *testing.T) {
	log := ui.NewLog(10)
	search := reactive.NewSignal("")
	levels := reactive.NewSignalFunc[[]ui.LogLevel](nil, nil)
	n := render(t, ui.LogView(log).Search(search).Levels(levels))
	log.Add(
		ui.LogLine{Time: "1", Text: "Service started"},
		ui.LogLine{Time: "2", Text: "Disk almost full, disk 2", Level: ui.LogWarning},
		ui.LogLine{Time: "3", Text: "Cannot reach disk", Level: ui.LogError},
		ui.LogLine{Time: "4", Text: "odd level", Level: ui.LogLevel(9)},
	)
	search.Set("DISK")
	marks := n.ByClass("sopro-log-text")
	if len(logShown(n)) != 2 || marks[0].Text() != "Disk almost full, disk 2" || strings.Count(marks[0].HTML(), "<mark>") != 2 {
		t.Fatalf("search: %v %s", logShown(n), n.HTML())
	}
	levels.Set([]ui.LogLevel{ui.LogError})
	if len(logShown(n)) != 1 {
		t.Fatalf("levels: %v", logShown(n))
	}
	first(t, n, "sopro-log-copy").Click()
	if dom.Clipboard() != "3 Error Cannot reach disk\n" || first(t, n, "sopro-log-copied").Text() != "Copied" {
		t.Fatalf("copied %q", dom.Clipboard())
	}
	dom.Advance(2000)
	if first(t, n, "sopro-log-copied").Text() != "" {
		t.Fatal("the note stayed")
	}
}

func TestLogViewMarksLettersThatChangeLength(t *testing.T) {
	log := ui.NewLog(10)
	search := reactive.NewSignal("")
	n := render(t, ui.LogView(log).Search(search))
	log.Add(ui.LogLine{Text: "İxȺ and ȺBC"})
	search.Set("x")
	line := first(t, n, "sopro-log-text")
	if line.Text() != "İxȺ and ȺBC" || !strings.Contains(line.HTML(), "<mark>x</mark>") {
		t.Fatalf("x: %q %s", line.Text(), line.HTML())
	}
	search.Set("ⱥb")
	line = first(t, n, "sopro-log-text")
	if line.Text() != "İxȺ and ȺBC" || !strings.Contains(line.HTML(), "<mark>ȺB</mark>") {
		t.Fatalf("ⱥb: %q %s", line.Text(), line.HTML())
	}
}

func TestLogViewFilteredAsLinesArrive(t *testing.T) {
	log := ui.NewLog(5)
	search := reactive.NewSignal("line 1")
	n := render(t, ui.LogView(log).Search(search))
	log.Add(logLines(1, 3)...)
	log.Add(logLines(10, 12)...) // line 1 leaves
	if got := strings.Join(logShown(n), ","); got != "line 10,line 11,line 12" {
		t.Fatalf("trimmed: %q", got)
	}
	log.Add(logLines(100, 120)...) // more than the log holds
	if got := strings.Join(logShown(n), ","); got != "line 116,line 117,line 118,line 119,line 120" {
		t.Fatalf("a large batch: %q", got)
	}
	search.Set("nothing like it")
	if len(logShown(n)) != 0 || first(t, n, "sopro-log-empty").Text() != "No results" || !first(t, n, "sopro-log-copy").BoolProp("disabled") {
		t.Fatalf("nothing found: %s", n.HTML())
	}
	log.Clear()
	search.Set("")
	log.Add(logLines(1, 2)...)
	if got := strings.Join(logShown(n), ","); got != "line 1,line 2" || len(n.ByClass("sopro-log-empty")) != 0 {
		t.Fatalf("after Clear: %q", got)
	}
}

func TestLogViewCountsOnlyWhatArrives(t *testing.T) {
	log := ui.NewLog(100)
	log.Add(logLines(1, 50)...)
	follow := reactive.NewSignal(false)
	n := render(t, ui.LogView(log).Follow(follow))
	if got := first(t, n, "sopro-log-end").Text(); got != "To the end" {
		t.Fatalf("at the start: %q", got)
	}
	log.Add(logLines(51, 52)...)
	if got := first(t, n, "sopro-log-end").Text(); got != "2 new lines" {
		t.Fatalf("after two: %q", got)
	}
}

func TestLogViewUnknownLevelAndOlderLocale(t *testing.T) {
	old := ui.English
	old.LogLevels, old.Copy, old.LogToEnd, old.LogNewLines = [4]string{}, "", "", nil
	ui.SetLocale(&old)
	defer ui.SetLocale(nil)
	log := ui.NewLog(10)
	n := render(t, ui.LogView(log).Levels(reactive.NewSignalFunc([]ui.LogLevel{ui.LogInfo}, nil)))
	log.Add(ui.LogLine{Text: "odd", Level: ui.LogLevel(9)})
	if len(logShown(n)) != 1 || first(t, n, "sopro-log-level").Text() != "Info" || first(t, n, "sopro-log-copy").Text() != "Copy" {
		t.Fatalf("%s", n.HTML())
	}
}

// BenchmarkLogViewAdd is a line arriving in a full log that is on screen.
func BenchmarkLogViewAdd(b *testing.B) {
	for _, keep := range []int{1000, 50000} {
		for _, query := range []string{"", "line"} {
			b.Run(strconv.Itoa(keep)+"/search="+query, func(b *testing.B) {
				log := ui.NewLog(keep)
				dom.Reset()
				h := core.Mount(dom.Body(), ui.LogView(log).Search(reactive.NewSignal(query)))
				defer h.Unmount()
				log.Add(logLines(1, keep)...)
				line := logLines(1, 1)[0]
				b.ReportAllocs()
				for b.Loop() {
					log.Add(line)
					dom.Advance(1)
				}
			})
		}
	}
}
