package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
)

// ProgressEl is the result of ProgressBar.
type ProgressEl struct {
	value   reactive.Value[int]
	max     int
	label   string
	classes []string
}

// ProgressBar returns a bar that fills as value goes from 0 to 100 (or to
// Max). A nil value gives an indeterminate bar, for work whose length is
// not known. Label is what screen readers announce: always set it.
func ProgressBar(value reactive.Value[int]) *ProgressEl {
	return &ProgressEl{value: value, max: 100}
}

// Max sets the value that means complete (default 100).
func (p *ProgressEl) Max(n int) *ProgressEl { p.max = max(n, 1); return p }

// Label sets the accessible name, for example "Uploading report".
func (p *ProgressEl) Label(text string) *ProgressEl { p.label = text; return p }

// Class adds CSS classes.
func (p *ProgressEl) Class(names ...string) *ProgressEl {
	p.classes = append(p.classes, names...)
	return p
}

// Mount implements Component.
//
//go:noinline
func (p *ProgressEl) Mount(ctx *core.Context) dom.Node {
	bar := html.Div().Class("sopro-progress-bar")
	el := html.Div(bar).Class("sopro-progress").Class(p.classes...).Attr("role", "progressbar")
	if p.label != "" {
		el.Attr("aria-label", p.label)
	}
	if p.value == nil {
		return el.Class("sopro-progress--indeterminate").Mount(ctx)
	}
	sc := ctx.Scope()
	current := func() int { return min(max(p.value.Get(), 0), p.max) }
	el.Attr("aria-valuemin", "0").Attr("aria-valuemax", strconv.Itoa(p.max)).
		BindAttr("aria-valuenow", reactive.NewComputed(sc, func() string { return strconv.Itoa(current()) }, p.value))
	bar.BindStyle("width", reactive.NewComputed(sc, func() string {
		return strconv.Itoa(current()*100/p.max) + "%"
	}, p.value))
	return el.Mount(ctx)
}

// SkeletonEl is the result of Skeleton.
type SkeletonEl struct{ el *html.Element }

// Skeleton returns a grey placeholder with the shape of content that is
// still loading. It is hidden from screen readers: announce the loading
// itself once, with aria-busy on the region or a Spinner label.
func Skeleton() *SkeletonEl {
	return &SkeletonEl{html.Span().Class("sopro-skeleton").Attr("aria-hidden", "true")}
}

// SkeletonText returns lines placeholders with the height of text; the last
// one is shorter, like the end of a paragraph.
func SkeletonText(lines int) Component {
	box := html.Div().Class("sopro-skeleton-text").Attr("aria-hidden", "true")
	for i := 0; i < lines; i++ {
		line := html.Span().Class("sopro-skeleton")
		if i == lines-1 && lines > 1 {
			line.Style("width", "60%")
		}
		box.Add(line)
	}
	return box
}

// Width sets the width (default: all the space available).
func (s *SkeletonEl) Width(l Length) *SkeletonEl { s.el.Style("width", string(l)); return s }

// Height sets the height (default: one line of text).
func (s *SkeletonEl) Height(l Length) *SkeletonEl { s.el.Style("height", string(l)); return s }

// Circle makes the placeholder round, for an avatar. Give it equal width
// and height.
func (s *SkeletonEl) Circle() *SkeletonEl { s.el.Class("sopro-skeleton--circle"); return s }

// Class adds CSS classes.
func (s *SkeletonEl) Class(names ...string) *SkeletonEl { s.el.Class(names...); return s }

// Mount implements Component.
//
//go:noinline
func (s *SkeletonEl) Mount(ctx *core.Context) dom.Node { return s.el.Mount(ctx) }
