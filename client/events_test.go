package client

import (
	"testing"

	"github.com/soproui/sopro/dom"
)

func TestEvents(t *testing.T) {
	dom.Reset()
	api := New("/api")
	token := "one"
	api.OnRequest = func(r *dom.Request) { r.Headers = append(r.Headers, [2]string{"Authorization", token}) }
	var failed error
	api.OnError = func(err error) { failed = err }
	var got []Event
	s := Events(api, "/live", func(e Event) { got = append(got, e) })
	last := func() *dom.EventStream { all := dom.EventStreams(); return all[len(all)-1] }
	header := func(name string) string { return Headers(last().Request.Headers).Get(name) }

	if s.State().Get() != Connecting || last().Request.URL != "/api/live" || header("Accept") != "text/event-stream" || header("Authorization") != "one" {
		t.Fatalf("request: %+v", last().Request)
	}
	last().Say("open", "", "", "")
	last().Say("event", "message", "a", "7")
	last().Say("event", "tick", "b", "")
	if s.State().Get() != Open || len(got) != 2 || got[0] != (Event{"message", "a", "7"}) || got[1] != (Event{"tick", "b", "7"}) {
		t.Fatalf("events: %+v", got)
	}

	// It falls: opened again after the wait, from the last event, with what
	// the client adds now.
	token = "two"
	last().Say("end", "200", "", "")
	if s.State().Get() != Connecting || len(dom.EventStreams()) != 1 {
		t.Fatal("it waits before it opens again")
	}
	dom.Advance(3000)
	if len(dom.EventStreams()) != 2 || header("Last-Event-ID") != "7" || header("Authorization") != "two" {
		t.Fatalf("second request: %+v", last().Request)
	}
	// Each try that does not open waits twice as long.
	last().Say("end", "0", "", "refused")
	dom.Advance(5999)
	if len(dom.EventStreams()) != 2 {
		t.Fatal("too soon")
	}
	dom.Advance(1)
	if len(dom.EventStreams()) != 3 {
		t.Fatal("not opened after six seconds")
	}
	// What the server asks for is used, and an opening starts the count over.
	last().Say("open", "", "", "")
	last().Say("retry", "500", "", "")
	last().Say("end", "200", "", "")
	dom.Advance(500)
	if len(dom.EventStreams()) != 4 || failed != nil {
		t.Fatal("the wait the server asked for")
	}
	// A refusal is the end.
	last().Say("end", "401", `{"message":"log in"}`, "")
	dom.Advance(60000)
	if s.State().Get() != Ended || !IsStatus(s.Err(), 401) || s.Err().Error() != "log in" || failed != s.Err() || len(dom.EventStreams()) != 4 {
		t.Fatalf("refused: %v, %v", s.State().Get(), s.Err())
	}
}

func TestEventsClose(t *testing.T) {
	dom.Reset()
	calls := 0
	var s *Stream
	s = Events(New(""), "/live", func(Event) { calls++; s.Close() })
	first := dom.EventStreams()[0]
	first.Say("open", "", "", "")
	first.Say("event", "message", "a", "")
	first.Say("event", "message", "b", "")
	if calls != 1 || !first.Closed || s.State().Get() != Ended {
		t.Fatalf("closed in its own event: %d calls", calls)
	}
	s.Close()

	// Closed while it waits: it does not open again.
	s = Events(New(""), "/live", func(Event) {})
	dom.EventStreams()[1].Say("end", "0", "", "down")
	s.Close()
	dom.Advance(60000)
	if len(dom.EventStreams()) != 2 {
		t.Fatal("opened after Close")
	}
	// 204 is how a server says there is no more.
	s = Events(New(""), "/live", func(Event) {})
	dom.EventStreams()[2].Say("end", "204", "", "")
	dom.Advance(60000)
	if s.State().Get() != Ended || s.Err() != nil || len(dom.EventStreams()) != 3 {
		t.Fatal("204 ends without an error")
	}
	if n := dom.LiveCallbacks(); n != 0 {
		t.Fatalf("%d callbacks left", n)
	}
}

func TestErrorsOfOtherFrameworksAndOnResponse(t *testing.T) {
	dom.Reset()
	api := New("")
	var status int
	var left string
	api.OnResponse = func(s int, h Headers) { status, left = s, h.Get("X-Left") }
	dom.SetFetch(func(req dom.Request, done func(dom.Response, error)) func() {
		if !req.WantHeaders {
			t.Error("the headers were not asked for")
		}
		done(dom.Response{Status: 422, Headers: [][2]string{{"x-left", "9"}},
			Body: `{"message":"invalid","errors":{"email":["taken","long"],"name":"required","odd":{"a":1},"none":[]}}`}, nil)
		return func() {}
	})
	var err error
	api.Do("POST", "/x", nil, func(e error) { err = e })
	fields := err.(*StatusError).FieldErrors()
	if len(fields) != 2 || fields["email"] != "taken" || fields["name"] != "required" || err.Error() != "invalid" {
		t.Fatalf("fields = %v, %v", fields, err)
	}
	if status != 422 || left != "9" {
		t.Fatalf("answer seen: %d, %q", status, left)
	}
}

func TestRefresh(t *testing.T) {
	var answers []func(int, error)
	r := NewResource(nil, func(done func(int, error)) func() {
		answers = append(answers, done)
		return func() {}
	})
	var states []State
	r.State().Subscribe(func() { states = append(states, r.State().Get()) })
	r.Refresh() // nothing was loaded yet: a load like any other
	answers[1](1, nil)
	states = nil

	r.Refresh()
	if r.State().Get() != Ready || !r.Refreshing().Get() || r.Data().Get() != 1 {
		t.Fatal("a refresh shows what there was")
	}
	answers[2](2, nil)
	if r.Data().Get() != 2 || r.Refreshing().Get() {
		t.Fatal("refreshed")
	}
	r.Refresh()
	answers[3](0, &NetworkError{errText("down")})
	if r.State().Get() != Ready || r.Data().Get() != 2 || r.Err() == nil || r.Refreshing().Get() {
		t.Fatal("a refresh that fails keeps what is shown")
	}
	r.Refresh()
	answers[4](3, nil)
	if r.Err() != nil || len(states) != 0 {
		t.Fatalf("err %v, states %v", r.Err(), states)
	}
	r.Refresh()
	r.Reload()
	if r.State().Get() != Loading || r.Refreshing().Get() {
		t.Fatal("a reload takes the place of a refresh")
	}
}

type errText string

func (e errText) Error() string { return string(e) }
