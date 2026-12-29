package ui

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// LogLevel says how much a line of a log matters.
type LogLevel int

// The levels of a log. A line without one is information.
const (
	LogInfo LogLevel = iota
	LogWarning
	LogError
	LogDebug
)

// LogLine is one line of a log. Time is shown as it is written.
type LogLine struct {
	Time  string
	Text  string
	Level LogLevel
}

// logEntry is a line and its number, which is never given twice.
type logEntry struct {
	seq  int
	line LogLine
}

// Log holds the lines a LogView shows: the last ones, as many as NewLog was
// told to keep.
type Log struct {
	keep    int
	seq     int
	redone  int // how many times the last line was written again
	entries *reactive.Signal[[]logEntry]
}

// NewLog returns an empty log that keeps the last keep lines.
func NewLog(keep int) *Log {
	return &Log{keep: max(keep, 1), entries: reactive.NewSignalFunc[[]logEntry](nil, nil)}
}

// Add appends lines, dropping the oldest ones beyond what is kept. Give it
// at once the lines that arrived together: the screen is updated once.
func (l *Log) Add(lines ...LogLine) {
	if len(lines) == 0 {
		return
	}
	// What was appended to is never written over: the lines already given
	// to a reader stay as they were.
	all := l.entries.Get()
	// Of a batch larger than the log only the end is kept, in memory of its
	// own: a slice of the whole batch would hold all of it.
	if over := len(lines) - l.keep; over >= 0 {
		l.seq += over
		lines, all = lines[over:], nil
	}
	for _, line := range lines {
		line.Level = line.Level.known()
		l.seq++
		all = append(all, logEntry{l.seq, line})
	}
	if len(all) > l.keep {
		all = all[len(all)-l.keep:]
	}
	l.entries.Set(all)
}

// Replace makes the log hold what the source has now, for one that is read
// whole each time: a file, or a command that is running. The lines the log
// already has stay as they are and only the new ones are added, so the
// reader keeps their place. A last line that was cut or changed, such as one
// that counts a progress, is written again; when the lines are of another
// text the log starts over.
//
//	ui.Every(ctx.Scope(), 2000, func() { log.Replace(ui.LogLines(text)...) })
func (l *Log) Replace(lines ...LogLine) {
	old := l.entries.Get()
	if at := overlap(old, lines); at >= len(old) {
		l.Add(lines[at:]...)
		return
	}
	if n := len(old) - 1; n > 0 && len(lines) > n {
		if at := overlap(old[:n], lines); at >= n {
			l.seq--
			l.redone++
			// Of its own memory: what a reader holds is not written over.
			l.entries.Set(slices.Clone(old[:n]))
			l.Add(lines[at:]...)
			return
		}
	}
	reactive.Batch(func() {
		l.Clear()
		l.Add(lines...)
	})
}

// Tail adds what is new in lines, the last ones of a source that shows only
// so many each time it is asked. The lines that are also the end of the log
// are not added again. When none is, some were missed in between, and the
// ones that came go after the ones the log has.
func (l *Log) Tail(lines ...LogLine) {
	l.Add(lines[overlap(l.entries.Get(), lines):]...)
}

// overlap returns how many of the first lines the log ends with. When there
// are more of them than the log holds, what has to match is the whole log.
func overlap(old []logEntry, lines []LogLine) int {
	if len(old) == 0 {
		return 0
	}
	for at := len(lines); at > 0; at-- {
		n := min(at, len(old))
		same := true
		for i := 1; i <= n && same; i++ {
			line := lines[at-i]
			line.Level = line.Level.known()
			same = old[len(old)-i].line == line
		}
		if same {
			return at
		}
	}
	return 0
}

// LogLines returns the lines of a text, for Add, Replace and Tail. The end
// of the line at the end of the text does not make an empty one.
func LogLines(text string) []LogLine {
	text = strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if text == "" {
		return nil
	}
	var out []LogLine
	for _, line := range strings.Split(text, "\n") {
		out = append(out, LogLine{Text: line})
	}
	return out
}

// Clear removes every line.
func (l *Log) Clear() { l.entries.Set(nil) }

// LogViewEl is the result of LogView.
type LogViewEl struct {
	log     *Log
	height  Length
	label   string
	search  reactive.Value[string]
	levels  reactive.Value[[]LogLevel]
	follow  *reactive.Signal[bool]
	classes []string
}

// LogView shows the lines of a log in a box that scrolls, creating only the
// ones in view, so that thousands cost what a screenful does. A long line is
// not wrapped: the box scrolls sideways.
//
// While the reader is at the end, the view follows the lines that arrive.
// Scrolled up, it stays, and a button leads back to the end. A button
// copies the lines shown.
//
//	log := ui.NewLog(5000)
//	ui.Every(ctx.Scope(), 2000, func() { log.Add(read()...) })
//	return ui.LogView(log).Height(ui.VH(60)).Label("Service log")
func LogView(log *Log) *LogViewEl { return &LogViewEl{log: log, height: Px(320)} }

// Height sets the height of the box of the lines, 320 pixels by default.
func (v *LogViewEl) Height(l Length) *LogViewEl { v.height = l; return v }

// Label names the log for assistive technology.
func (v *LogViewEl) Label(text string) *LogViewEl { v.label = text; return v }

// Search shows only the lines that contain text, whatever the case of its
// letters, and marks what was found.
func (v *LogViewEl) Search(text reactive.Value[string]) *LogViewEl { v.search = text; return v }

// Levels shows only the lines of these levels. An empty list shows all.
func (v *LogViewEl) Levels(levels reactive.Value[[]LogLevel]) *LogViewEl { v.levels = levels; return v }

// Follow binds whether the view follows the end to s: it turns false when
// the reader scrolls up and true at the end, and setting it true goes there.
func (v *LogViewEl) Follow(s *reactive.Signal[bool]) *LogViewEl { v.follow = s; return v }

// Class adds CSS classes.
func (v *LogViewEl) Class(names ...string) *LogViewEl {
	v.classes = append(v.classes, names...)
	return v
}

// logRowHeight is the height of every line, in pixels.
const logRowHeight = 24

// logRow is a line in view: what was searched is part of it, so that a
// change of the search draws the line again.
type logRow struct {
	entry  logEntry
	needle string
}

// Mount implements Component.
//
//go:noinline
func (v *LogViewEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	texts := logTexts()
	tail := v.follow
	if tail == nil {
		tail = reactive.NewSignal(true)
	}
	deps := []reactive.Source{v.log.entries}
	if v.search != nil {
		deps = append(deps, v.search)
	}
	if v.levels != nil {
		deps = append(deps, v.levels)
	}
	filter := &logFilter{view: v}
	shown := reactive.NewComputedFunc(sc, filter.entries, nil, deps...)
	var scroller html.Ref
	count := func() int { return len(shown.Get()) }
	rng, measure := follow(ctx, &scroller, shown, count, logRowHeight, spare)

	// seen is the last line that was in view while following, top where the
	// box was last scrolled to, and before what was shown then.
	// What the log held before the view existed did not arrive.
	seen, top := 0, 0
	if all := v.log.entries.Get(); len(all) > 0 {
		seen = all[len(all)-1].seq
	}
	var before []logEntry
	var cancel func()
	stop := func() {
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	ctx.OnCleanup(stop)
	end := func() {
		stop()
		// After the rows are on the page: the box cannot be scrolled past
		// what it holds.
		cancel = dom.SetTimeout(0, func() {
			cancel = nil
			if n, ok := scroller.Node(); ok {
				_, height := n.Extent()
				top = max(0, count()*logRowHeight-height)
				n.SetScrollTop(top)
				measure()
			}
		})
	}
	ctx.OnMount(func() {
		reactive.NewEffect(sc, func() {
			rows := shown.Get()
			if tail.Get() {
				if all := v.log.entries.Get(); len(all) > 0 {
					seen = all[len(all)-1].seq
				}
				end()
			} else {
				stop()
				// Lines that left from the start of the log would push
				// what is being read up.
				if all := v.log.entries.Get(); len(all) > 0 {
					gone := 0
					for gone < len(before) && before[gone].seq < all[0].seq {
						gone++
					}
					if n, ok := scroller.Node(); ok && gone > 0 {
						top = max(0, n.ScrollTop()-gone*logRowHeight)
						n.SetScrollTop(top)
					}
				}
			}
			before = rows
		}, shown, tail)
		// A box that got shorter would leave the last lines below it.
		if n, ok := scroller.Node(); ok {
			ctx.OnCleanup(n.OnResize(func() {
				if tail.Get() {
					end()
				}
			}))
		}
	})

	arrived := reactive.NewComputed(sc, func() int {
		if tail.Get() {
			return 0
		}
		rows := shown.Get()
		at, _ := slices.BinarySearchFunc(rows, seen+1, func(e logEntry, seq int) int { return e.seq - seq })
		return len(rows) - at
	}, shown, tail)
	away := reactive.NewComputed(sc, func() bool { return !tail.Get() }, tail)

	pad := func(rows func() int) Component {
		return html.Div().Class("sopro-log-pad").
			BindStyle("height", pixels(sc, rows, logRowHeight, shown, rng))
	}
	// Only the lines in view are copied out of the ones shown.
	inView := []reactive.Source{shown, rng}
	if v.search != nil {
		inView = append(inView, v.search)
	}
	visible := reactive.NewComputedFunc(sc, func() []logRow {
		all, r, needle := shown.Get(), rng.Get(), v.needle()
		r.to = min(r.to, len(all))
		out := make([]logRow, 0, max(0, r.to-r.from))
		for i := r.from; i < r.to; i++ {
			out = append(out, logRow{all[i], needle})
		}
		return out
	}, slices.Equal[[]logRow], inView...)
	list := html.Div(
		pad(func() int { return rng.Get().from }),
		core.For(visible, func(r logRow) logKey { return logKey{r.entry.seq, r.needle} },
			func(r logRow) Component { return logLine(r, texts) }),
		pad(func() int { return count() - rng.Get().to }),
	).Class("sopro-log-lines").Ref(&scroller).
		// What arrives is not read out: it would not stop.
		Attr("role", "log").Attr("aria-live", "off").Attr("tabindex", "0").
		Style("height", string(v.height)).
		On("scroll", func(dom.Event) {
			measure()
			n, ok := scroller.Node()
			if !ok {
				return
			}
			at := n.ScrollTop()
			_, height := n.Extent()
			switch {
			case at+height >= count()*logRowHeight-4:
				top = at
				tail.Set(true)
			case at < top:
				top = at
				tail.Set(false)
			default:
				top = at
			}
		})
	if v.label != "" {
		list.Attr("aria-label", v.label)
	}

	copied := reactive.NewSignal(false)
	var forget func()
	ctx.OnCleanup(func() {
		if forget != nil {
			forget()
		}
	})
	copyButton := Button(texts.Copy).Size(Small).Variant(Ghost).Class("sopro-log-copy").OnClick(func() {
		var all strings.Builder
		for _, e := range shown.Get() {
			all.WriteString(e.line.Time + " " + texts.LogLevels[e.line.Level] + " " + e.line.Text + "\n")
		}
		dom.CopyText(all.String(), func(ok bool) {
			if !ok || sc.Disposed() {
				return
			}
			copied.Set(true)
			if forget != nil {
				forget()
			}
			forget = dom.SetTimeout(2000, func() { copied.Set(false) })
		})
	})

	// A search or a level that leaves nothing says so: an empty box would
	// look like a log with nothing in it.
	nothing := reactive.NewComputed(sc, func() bool {
		return len(shown.Get()) == 0 && len(v.log.entries.Get()) > 0
	}, shown)
	empty := reactive.NewComputed(sc, func() bool { return len(shown.Get()) == 0 }, shown)
	copyButton.Disabled(empty)

	return html.Div(
		html.Div(
			html.Span(core.If(copied, html.Text(texts.Copied), nil)).Class("sopro-log-copied").Attr("role", "status"),
			copyButton,
		).Class("sopro-log-bar"),
		html.Div(
			list,
			core.If(nothing, core.Func(func(*core.Context) core.Component {
				return html.Div(html.Text(texts.NoResults)).Class("sopro-log-empty").Attr("role", "status")
			}), nil),
			core.If(away, core.Func(func(*core.Context) core.Component {
				button := Button("").Size(Small).Class("sopro-log-end").OnClick(func() {
					tail.Set(true)
					if n, ok := scroller.Node(); ok {
						n.Focus() // the button is about to go
					}
				})
				button.el.Add(TextFunc(arrived, func(n int) string {
					if n == 0 {
						return texts.LogToEnd
					}
					return texts.LogNewLines(n)
				}))
				return button
			}), nil),
		).Class("sopro-log-frame"),
	).Class("sopro-log").Class(v.classes...).Mount(ctx)
}

// logKey identifies a line on the screen.
type logKey struct {
	seq    int
	needle string
}

// known returns the level, or LogInfo for a number that is none.
func (l LogLevel) known() LogLevel {
	if l < LogInfo || l > LogDebug {
		return LogInfo
	}
	return l
}

// needle is what is searched for, in lower case.
func (v *LogViewEl) needle() string {
	if v.search == nil {
		return ""
	}
	return strings.ToLower(v.search.Get())
}

// logFilter remembers what the search and the levels let through, so that
// the lines that arrive are the only ones looked at.
type logFilter struct {
	view   *LogViewEl
	needle string
	levels []LogLevel
	last   int // the number of the last line looked at
	redone int // what the log said when it was looked at
	out    []logEntry
}

// entries returns the lines shown. Without a search or levels they are the
// ones of the log, and nothing is copied.
func (f *logFilter) entries() []logEntry {
	needle := f.view.needle()
	var levels []LogLevel
	if f.view.levels != nil {
		levels = f.view.levels.Get()
	}
	all := f.view.log.entries.Get()
	if needle == "" && len(levels) == 0 {
		f.out, f.last = nil, 0
		f.needle, f.levels = "", nil
		return all
	}
	if redone := f.view.log.redone; needle != f.needle || !slices.Equal(levels, f.levels) || redone != f.redone {
		f.redone = redone
		f.needle, f.levels = needle, slices.Clone(levels)
		f.out, f.last = nil, 0
	}
	if len(all) == 0 {
		f.out = nil
		return nil
	}
	gone := 0
	for gone < len(f.out) && f.out[gone].seq < all[0].seq {
		gone++
	}
	f.out = f.out[gone:]
	// The numbers of the lines of a log follow one another.
	for _, e := range all[min(len(all), max(0, f.last-all[0].seq+1)):] {
		if len(levels) > 0 && !slices.Contains(levels, e.line.Level) {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(e.line.Text), needle) {
			continue
		}
		f.out = append(f.out, e)
	}
	f.last = all[len(all)-1].seq
	return f.out
}

// logTexts returns the texts of the locale, with English where a locale
// written before the log view has none: a button without a name cannot be
// used with a screen reader.
func logTexts() *Locale {
	t := *CurrentLocale()
	or := func(s *string, english string) {
		if *s == "" {
			*s = english
		}
	}
	for i := range t.LogLevels {
		or(&t.LogLevels[i], English.LogLevels[i])
	}
	or(&t.LogToEnd, English.LogToEnd)
	or(&t.Copy, English.Copy)
	or(&t.Copied, English.Copied)
	or(&t.NoResults, English.NoResults)
	if t.LogNewLines == nil {
		t.LogNewLines = English.LogNewLines
	}
	return &t
}

func logLine(r logRow, texts *Locale) Component {
	level := r.entry.line.Level
	return html.Div(
		html.Span(html.Text(r.entry.line.Time)).Class("sopro-log-time"),
		html.Span(html.Text(texts.LogLevels[level])).Class("sopro-log-level"),
		html.Span(marked(r.entry.line.Text, r.needle)...).Class("sopro-log-text"),
	).Class("sopro-log-line", "sopro-log-line--"+strconv.Itoa(int(level))).
		Style("height", strconv.Itoa(logRowHeight)+"px")
}

// marked returns text with what was searched marked. needle is in lower
// case.
func marked(text, needle string) []core.Component {
	if needle == "" {
		return []core.Component{html.Text(text)}
	}
	// The lower case of a letter may take more or fewer bytes than the
	// letter: at says where in text each byte of lower comes from.
	var lower []byte
	var at []int
	for i, r := range text {
		lower = utf8.AppendRune(lower, unicode.ToLower(r))
		for len(at) < len(lower) {
			at = append(at, i)
		}
	}
	at = append(at, len(text))
	var out []core.Component
	done, from := 0, 0
	for {
		found := strings.Index(string(lower[from:]), needle)
		if found < 0 {
			break
		}
		start := at[from+found]
		from += found + len(needle)
		end := at[from]
		if start > done {
			out = append(out, html.Text(text[done:start]))
		}
		if end > start {
			out = append(out, html.El("mark", html.Text(text[start:end])))
		}
		done = max(done, end)
	}
	if done < len(text) {
		out = append(out, html.Text(text[done:]))
	}
	return out
}
