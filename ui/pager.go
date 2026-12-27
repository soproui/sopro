package ui

import (
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui/icons"
)

// PagerEl is the pager built by Pager.
type PagerEl struct {
	page    *reactive.Signal[int]
	pages   reactive.Value[int]
	count   reactive.Value[int]
	perPage reactive.Value[int]
	size    *reactive.Signal[int]
	options []int
}

// Pager returns the pages of a long list as a management system shows
// them: the first and the last page, the one before and the one after, and
// numbers to go to, the ones around the page shown. page is 1-based and is
// what the controls change; pages is the number of pages.
//
//	ui.Pager(view.Page(), view.Pages()).
//	    Items(view.Count(), view.PageSize()).   // "1 - 15 of 77 items"
//	    Sizes(view.PageSize(), 15, 30, 60)      // "items per page"
//
// Pagination is the small one: previous, next and "Page 2 of 5". The texts
// come from the locale.
func Pager(page *reactive.Signal[int], pages reactive.Value[int]) *PagerEl {
	return &PagerEl{page: page, pages: pages}
}

// Items says which items the page shows and how many there are, as in
// "1 - 15 of 77 items". count is how many items the list has and perPage
// how many a page holds.
func (p *PagerEl) Items(count, perPage reactive.Value[int]) *PagerEl {
	p.count, p.perPage = count, perPage
	return p
}

// Sizes adds the choice of how many items a page holds. Choosing one goes
// back to the first page.
func (p *PagerEl) Sizes(size *reactive.Signal[int], options ...int) *PagerEl {
	p.size, p.options = size, options
	return p
}

// PageSlots returns what a row of page numbers shows for a list of total
// pages at page current: the first and the last page, the page shown with
// its neighbors, and 0 where pages are left out. Up to seven pages are
// shown whole.
func PageSlots(current, total int) []int {
	if total <= 0 {
		return nil
	}
	if total <= 7 {
		slots := make([]int, total)
		for i := range slots {
			slots[i] = i + 1
		}
		return slots
	}
	// The numbers between the two ends are a window that leans on an end
	// when the page is near it.
	from, to := current-1, current+1
	if current <= 4 {
		from, to = 2, 5
	} else if current >= total-3 {
		from, to = total-4, total-1
	}
	slots := []int{1}
	if from > 2 {
		slots = append(slots, 0)
	}
	for n := from; n <= to; n++ {
		slots = append(slots, n)
	}
	if to < total-1 {
		slots = append(slots, 0)
	}
	return append(slots, total)
}

// Mount implements Component.
//
//go:noinline
func (p *PagerEl) Mount(ctx *core.Context) dom.Node {
	sc := ctx.Scope()
	// A page past the end is shown and treated as the last one, as in
	// Pagination.
	total := func() int { return max(p.pages.Get(), 1) }
	current := func() int { return min(max(p.page.Get(), 1), total()) }
	atStart := reactive.NewComputed(sc, func() bool { return current() <= 1 }, p.page, p.pages)
	atEnd := reactive.NewComputed(sc, func() bool { return current() >= total() }, p.page, p.pages)
	status := reactive.NewComputed(sc, func() string { return locale.PageOf(current(), total()) }, p.page, p.pages)
	// One value for the page and the pages, so that the numbers are built
	// once for a change.
	at := reactive.NewComputed(sc, func() [2]int { return [2]int{current(), total()} }, p.page, p.pages)
	move := func(icon core.Component, label string, off reactive.Value[bool], to func() int) Component {
		return IconButton(icon).Label(label).Size(Small).Disabled(off).OnClick(func() { p.page.Set(to()) })
	}
	nav := html.Nav(
		move(icons.FirstPage(), locale.FirstPage, atStart, func() int { return 1 }),
		move(icons.ChevronLeft(), locale.PreviousPage, atStart, func() int { return current() - 1 }),
		core.Switch[[2]int](at, func(at [2]int) Component {
			list := html.Ol().Class("sopro-pagination-pages")
			for _, n := range PageSlots(at[0], at[1]) {
				if n == 0 {
					list.Add(html.Li(html.Text("…")).Class("sopro-pagination-gap").Attr("aria-hidden", "true"))
					continue
				}
				b := html.Button(html.Text(strconv.Itoa(n))).Class("sopro-pagination-page").
					Attr("type", "button").Attr("aria-label", locale.PageNumber(n)).
					On("click", func(dom.Event) { p.page.Set(n) })
				if n == at[0] {
					b.Attr("aria-current", "page")
				}
				list.Add(html.Li(b))
			}
			return list
		}),
		// The numbers say where one is; the sentence is for who hears it.
		html.Span(html.TextOf(status)).Class("sopro-pagination-status", "sopro-sr-only").Attr("aria-live", "polite"),
		move(icons.ChevronRight(), locale.NextPage, atEnd, func() int { return current() + 1 }),
		move(icons.LastPage(), locale.LastPage, atEnd, total),
	).Class("sopro-pagination").Attr("aria-label", locale.Pagination)

	if p.size != nil {
		chosen := reactive.NewComputed(sc, func() string { return strconv.Itoa(p.size.Get()) }, p.size)
		choice := html.El("select").Attr("aria-label", locale.ItemsPerPage).
			On("change", func(e dom.Event) {
				if n, err := strconv.Atoi(e.Value()); err == nil {
					reactive.Batch(func() {
						p.size.Set(n)
						p.page.Set(1)
					})
				}
			})
		for _, n := range p.options {
			option := html.El("option", html.Text(strconv.Itoa(n))).Attr("value", strconv.Itoa(n))
			if n == p.size.Get() {
				// The value of a select is set before it has options.
				option.Attr("selected", "")
			}
			choice.Add(option)
		}
		nav.Add(html.Span(choice.BindProp("value", chosen), html.Span(html.Text(locale.ItemsPerPage)).Attr("aria-hidden", "true")).
			Class("sopro-pagination-size"))
	}
	if p.count != nil {
		text := reactive.NewComputed(sc, func() string {
			count, size := p.count.Get(), p.perPage.Get()
			if count == 0 {
				return locale.ItemsOf(0, 0, 0)
			}
			if size <= 0 {
				return locale.ItemsOf(1, count, count)
			}
			from := (current()-1)*size + 1
			return locale.ItemsOf(from, min(from+size-1, count), count)
		}, p.page, p.pages, p.count, p.perPage)
		nav.Add(html.Span(html.TextOf(text)).Class("sopro-pagination-items"))
	}
	return nav.Mount(ctx)
}
