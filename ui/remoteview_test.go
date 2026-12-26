package ui_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// remoteServer is a list of numbered rows behind a RemoteView. Requests
// are answered when the test says so.
type remoteServer struct {
	total    int
	asked    []string
	canceled int
	pending  []func(err error)
}

func (s *remoteServer) load(q ui.RemoteQuery, done func([]int, int, error)) func() {
	text := fmt.Sprintf("page=%d size=%d q=%s sort=%s desc=%v", q.Page, q.PageSize, q.Search, q.Sort.Field, q.Sort.Desc)
	for _, field := range []string{"plan", "active"} {
		if value, ok := q.Filters[field]; ok {
			text += " " + field + "=" + value
		}
	}
	s.asked = append(s.asked, text)
	answered := false
	s.pending = append(s.pending, func(err error) {
		if answered {
			return
		}
		answered = true
		if err != nil {
			done(nil, 0, err)
			return
		}
		var rows []int
		for i := (q.Page - 1) * q.PageSize; i < min(q.Page*q.PageSize, s.total); i++ {
			rows = append(rows, i+1)
		}
		done(rows, s.total, nil)
	})
	return func() {
		if !answered {
			answered = true
			s.canceled++
		}
	}
}

// answer answers every request waiting, the oldest first.
func (s *remoteServer) answer() {
	waiting := s.pending
	s.pending = nil
	for _, respond := range waiting {
		respond(nil)
	}
}

func (s *remoteServer) last() string { return s.asked[len(s.asked)-1] }

func TestRemoteView(t *testing.T) {
	dom.Reset()
	sc := reactive.NewScope()
	srv := &remoteServer{total: 25}
	list := ui.NewRemoteView(sc, srv.load).PageSize(10)
	rows := func() string { return fmt.Sprint(list.Rows().Get()) }

	// What is set right after creating the view is part of the first request.
	list.Search().Set("ana")
	list.Filter("plan").Set("pro")
	list.Sort().Set(ui.SortBy{Field: "name", Desc: true})
	list.Page().Set(2)
	if len(srv.asked) != 0 || !list.Loading().Get() {
		t.Fatalf("before the turn ends: asked %v, loading %v", srv.asked, list.Loading().Get())
	}
	dom.Advance(0)
	if len(srv.asked) != 1 || srv.last() != "page=2 size=10 q=ana sort=name desc=true plan=pro" {
		t.Fatalf("first request = %v", srv.asked)
	}
	if q := list.Query().Get(); q.Page != 2 || q.Filters["plan"] != "pro" {
		t.Fatalf("Query = %+v", q)
	}
	srv.answer()
	if rows() != "[11 12 13 14 15 16 17 18 19 20]" || list.Count().Get() != 25 || list.Pages().Get() != 3 || list.Loading().Get() || list.Failed().Get() {
		t.Fatalf("after the answer: rows %s, count %d, pages %d", rows(), list.Count().Get(), list.Pages().Get())
	}

	// Another page: asked at once, and the rows of before stay meanwhile.
	list.Page().Set(3)
	dom.Advance(0)
	if len(srv.asked) != 2 || srv.last() != "page=3 size=10 q=ana sort=name desc=true plan=pro" || !list.Loading().Get() || rows() != "[11 12 13 14 15 16 17 18 19 20]" {
		t.Fatalf("after changing the page: %v, rows %s", srv.asked, rows())
	}
	srv.answer()
	if rows() != "[21 22 23 24 25]" {
		t.Fatalf("the last page = %s", rows())
	}
	// The same page again asks for nothing.
	list.Page().Set(3)
	list.Search().Set("ana")
	dom.Advance(1000)
	if len(srv.asked) != 2 {
		t.Fatalf("a query already shown was asked again: %v", srv.asked)
	}

	// Typing waits to be quiet, goes back to the first page and asks once.
	list.Search().Set("an")
	if list.Page().Get() != 1 {
		t.Fatalf("a new search stayed on page %d", list.Page().Get())
	}
	dom.Advance(200)
	list.Search().Set("a")
	list.Filter("active").Set("true")
	dom.Advance(299)
	if len(srv.asked) != 2 {
		t.Fatalf("asked while typing: %v", srv.asked)
	}
	dom.Advance(1)
	if len(srv.asked) != 3 || srv.last() != "page=1 size=10 q=a sort=name desc=true plan=pro active=true" {
		t.Fatalf("after typing: %v", srv.asked)
	}
	// A change while the request is in flight cancels it, and its answer,
	// were it to come, is ignored.
	late := srv.pending[0]
	list.Sort().Set(ui.SortBy{Field: "city"})
	dom.Advance(0)
	if srv.canceled != 1 || len(srv.asked) != 4 || srv.last() != "page=1 size=10 q=a sort=city desc=false plan=pro active=true" {
		t.Fatalf("after sorting during a request: canceled %d, %v", srv.canceled, srv.asked)
	}
	srv.total = 3
	srv.pending[1](nil)
	late(nil)
	if rows() != "[1 2 3]" || list.Pages().Get() != 1 {
		t.Fatalf("rows after an answer out of order = %s", rows())
	}
	// A filter emptied is not sent.
	list.Filter("plan").Set("")
	dom.Advance(300)
	if srv.last() != "page=1 size=10 q=a sort=city desc=false active=true" {
		t.Fatalf("after clearing a filter: %s", srv.last())
	}
	srv.answer()

	// A failure keeps the rows; Reload tries again.
	list.Page().Set(2)
	dom.Advance(0)
	srv.pending[0](errors.New("no network"))
	srv.pending = nil
	if !list.Failed().Get() || list.Err() == nil || list.Err().Error() != "no network" || rows() != "[1 2 3]" || list.Loading().Get() {
		t.Fatalf("after a failure: failed %v, err %v, rows %s", list.Failed().Get(), list.Err(), rows())
	}
	asked := len(srv.asked)
	list.Reload()
	dom.Advance(0)
	if len(srv.asked) != asked+1 || list.Failed().Get() || list.Err() != nil {
		t.Fatalf("Reload after a failure: %v", srv.asked[asked:])
	}
	// A page past the end: a server that answers nothing is asked for the last one.
	srv.total = 25
	srv.answer()
	list.Page().Set(9)
	dom.Advance(0)
	srv.answer()
	dom.Advance(0)
	if list.Page().Get() != 3 || srv.last() != "page=3 size=10 q=a sort=city desc=false active=true" {
		t.Fatalf("a page past the end: page %d, %s", list.Page().Get(), srv.last())
	}
	srv.answer()
	if rows() != "[21 22 23 24 25]" {
		t.Fatalf("rows of the last page = %s", rows())
	}

	// The screen leaves: what is in flight is canceled and nothing else is asked.
	list.Page().Set(1)
	dom.Advance(0)
	canceled, asked := srv.canceled, len(srv.asked)
	sc.Dispose()
	list.Page().Set(2)
	list.Reload()
	dom.Advance(1000)
	if srv.canceled != canceled+1 || len(srv.asked) != asked || dom.LiveCallbacks() != 0 {
		t.Fatalf("after the screen left: canceled %d (was %d), asked %d (was %d), callbacks %d",
			srv.canceled, canceled, len(srv.asked), asked, dom.LiveCallbacks())
	}
}

func TestRemoteViewEndless(t *testing.T) {
	dom.Reset()
	sc := reactive.NewScope()
	defer sc.Dispose()
	srv := &remoteServer{total: 7}
	list := ui.NewRemoteView(sc, srv.load).PageSize(3).Endless()
	rows := func() string { return fmt.Sprint(list.Rows().Get()) }
	dom.Advance(0)
	list.More() // nothing to add to yet
	srv.answer()
	if rows() != "[1 2 3]" || !list.HasMore().Get() || len(srv.asked) != 1 {
		t.Fatalf("first page: %s, more %v, asked %v", rows(), list.HasMore().Get(), srv.asked)
	}
	list.More()
	list.More() // while one is on its way
	dom.Advance(0)
	if len(srv.asked) != 2 || srv.last() != "page=2 size=3 q= sort= desc=false" {
		t.Fatalf("More asked %v", srv.asked)
	}
	srv.answer()
	if rows() != "[1 2 3 4 5 6]" || !list.HasMore().Get() {
		t.Fatalf("second page: %s", rows())
	}
	// A page that fails is asked for again by the next More.
	list.More()
	dom.Advance(0)
	srv.pending[0](errors.New("no network"))
	srv.pending = nil
	if !list.Failed().Get() || rows() != "[1 2 3 4 5 6]" {
		t.Fatalf("after a page failed: %s", rows())
	}
	list.More()
	dom.Advance(0)
	if srv.last() != "page=3 size=3 q= sort= desc=false" || len(srv.asked) != 4 {
		t.Fatalf("More after a failure asked %v", srv.asked)
	}
	srv.answer()
	if rows() != "[1 2 3 4 5 6 7]" || list.HasMore().Get() || list.Failed().Get() {
		t.Fatalf("the whole list: %s, more %v", rows(), list.HasMore().Get())
	}
	list.More()
	dom.Advance(0)
	if len(srv.asked) != 4 {
		t.Fatal("More asked past the end")
	}
	// A new order starts over; so does Reload.
	list.Sort().Set(ui.SortBy{Field: "name"})
	dom.Advance(0)
	srv.answer()
	if rows() != "[1 2 3]" || srv.last() != "page=1 size=3 q= sort=name desc=false" {
		t.Fatalf("after a new order: %s, %s", rows(), srv.last())
	}
	list.More()
	dom.Advance(0)
	srv.answer()
	list.Reload()
	dom.Advance(0)
	srv.answer()
	if rows() != "[1 2 3]" || srv.last() != "page=1 size=3 q= sort=name desc=false" {
		t.Fatalf("after Reload: %s, %s", rows(), srv.last())
	}
}

func TestEndlessRows(t *testing.T) {
	srv := &remoteServer{total: 7}
	var list *ui.RemoteView[int]
	wrap := render(t, core.Func(func(ctx *core.Context) core.Component {
		list = ui.NewRemoteView(ctx.Scope(), srv.load).PageSize(3).Endless()
		return ui.EndlessRows(ui.DataGrid(list.Rows(), func(n int) int { return n },
			ui.GridColumn[int]{Title: "N", Cell: func(n int) ui.Component { return ui.Text(fmt.Sprint(n)) }},
		), list, ui.Px(200))
	}))
	wrap = first(t, wrap, "sopro-datagrid-wrap")
	dom.Advance(0)
	srv.answer()
	dom.Advance(0)
	button := func() []dom.Node { return wrap.ByClass("sopro-datagrid-more") }
	if !strings.Contains(styleOf(wrap), "max-height: 200px") || len(wrap.ByClass("sopro-datagrid-row")) != 3 || len(button()) != 1 || button()[0].Text() != "Load more" {
		t.Fatalf("an endless grid: %s", wrap.HTML())
	}
	// Far from the end nothing is asked; near it, the next page.
	wrap.SetScrollEnd(900)
	dom.Advance(0)
	if len(srv.asked) != 1 {
		t.Fatalf("asked far from the end: %v", srv.asked)
	}
	wrap.SetScrollEnd(100)
	wrap.SetScrollEnd(90)
	dom.Advance(0)
	if len(srv.asked) != 2 {
		t.Fatalf("near the end: asked %v", srv.asked)
	}
	// Still near the end when the rows arrive: the next page follows.
	srv.answer()
	dom.Advance(0)
	dom.Advance(0)
	if len(wrap.ByClass("sopro-datagrid-row")) != 6 || len(srv.asked) != 3 {
		t.Fatalf("rows that do not fill the grid: %d rows, asked %v", len(wrap.ByClass("sopro-datagrid-row")), srv.asked)
	}
	srv.answer()
	dom.Advance(0)
	if len(wrap.ByClass("sopro-datagrid-row")) != 7 || len(button()) != 0 || len(srv.asked) != 3 {
		t.Fatalf("at the end of the list: %s", wrap.HTML())
	}
	// The button does what scrolling does.
	wrap.SetScrollTop(700)
	wrap.SetScrollEnd(900)
	list.Sort().Set(ui.SortBy{Field: "n"})
	dom.Advance(0)
	srv.answer()
	dom.Advance(0)
	if wrap.ScrollTop() != 0 {
		t.Fatalf("a list that started over is at %d", wrap.ScrollTop())
	}
	button()[0].ByClass("sopro-btn")[0].Click()
	dom.Advance(0)
	if srv.last() != "page=2 size=3 q= sort=n desc=false" {
		t.Fatalf("the button asked %s", srv.last())
	}
	srv.answer()
	dom.Advance(0)
}
