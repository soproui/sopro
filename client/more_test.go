package client_test

import (
	"errors"
	"testing"
	"time"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/dom"
)

func header(req dom.Request, name string) string {
	for _, h := range req.Headers {
		if h[0] == name {
			return h[1]
		}
	}
	return ""
}

func TestFormIsSentAsAForm(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	var failed error
	api.Do("POST", "/token", client.Form{{"user", "ana maria"}, {"word", "a&b=c"}}, func(err error) { failed = err })
	req := s.pending[0].req
	if req.Body != "user=ana%20maria&word=a%26b%3Dc" && req.Body != "user=ana+maria&word=a%26b%3Dc" {
		t.Fatalf("body = %q", req.Body)
	}
	if got := header(req, "Content-Type"); got != "application/x-www-form-urlencoded" {
		t.Fatalf("Content-Type = %q", got)
	}
	s.answer(0, 204, "")
	if failed != nil {
		t.Fatal(failed)
	}
}

func TestHeadAndOptionsGiveTheHeaders(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	var got client.Headers
	api.Head("/report.pdf", func(h client.Headers, err error) {
		if err != nil {
			t.Fatal(err)
		}
		got = h
	})
	c := s.pending[0]
	if c.req.Method != "HEAD" || !c.req.WantHeaders {
		t.Fatalf("request = %+v", c.req)
	}
	c.done(dom.Response{Status: 200, Headers: [][2]string{{"content-length", "1234"}}}, nil)
	if got.Get("Content-Length") != "1234" || got.Get("etag") != "" {
		t.Fatalf("headers = %v", got)
	}

	var allow string
	api.Options("/customers", func(h client.Headers, err error) { allow = h.Get("allow") })
	c = s.pending[1]
	if c.req.Method != "OPTIONS" {
		t.Fatalf("method = %q", c.req.Method)
	}
	c.done(dom.Response{Status: 204, Headers: [][2]string{{"allow", "GET, POST"}}}, nil)
	if allow != "GET, POST" {
		t.Fatalf("allow = %q", allow)
	}

	var missing error
	api.Head("/nothing", func(h client.Headers, err error) { missing = err })
	s.answer(2, 404, "")
	if !client.IsStatus(missing, 404) {
		t.Fatalf("err = %v", missing)
	}
}

func TestRetrySendsAgainWhatMayBeRepeated(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	api.Retry = client.Retry{Times: 2, Wait: time.Second}
	calls, got := 0, customer{}
	client.Get(api, "/customers/3", func(c customer, err error) {
		calls++
		if err != nil {
			t.Fatal(err)
		}
		got = c
	})
	s.pending[0].done(dom.Response{}, errors.New("offline"))
	if calls != 0 || len(s.pending) != 1 {
		t.Fatalf("after the failure: calls %d, requests %d", calls, len(s.pending))
	}
	dom.Advance(999)
	if len(s.pending) != 1 {
		t.Fatal("sent again before the pause was over")
	}
	dom.Advance(1)
	if len(s.pending) != 2 {
		t.Fatalf("requests = %d, want 2", len(s.pending))
	}
	s.answer(1, 503, "")
	dom.Advance(1999)
	if len(s.pending) != 2 {
		t.Fatal("the second pause is twice the first")
	}
	dom.Advance(1)
	s.answer(2, 200, `{"id":3,"name":"Ana"}`)
	if calls != 1 || got.Name != "Ana" {
		t.Fatalf("calls %d, got %+v", calls, got)
	}
}

func TestRetryGivesUpAndTellsTheLastError(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	api.Retry = client.Retry{Times: 1}
	seen := 0
	api.OnError = func(error) { seen++ }
	var failed error
	api.Do("DELETE", "/customers/3", nil, func(err error) { failed = err })
	s.answer(0, 502, "")
	dom.Advance(500)
	s.answer(1, 504, "")
	if !client.IsStatus(failed, 504) || seen != 1 || len(s.pending) != 2 {
		t.Fatalf("err %v, OnError %d times, requests %d", failed, seen, len(s.pending))
	}
}

func TestRetryNeverRepeatsAPostNorAnAnswer(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	api.Retry = client.Retry{Times: 3}
	var post, get error
	api.Do("POST", "/customers", customer{Name: "Ana"}, func(err error) { post = err })
	s.pending[0].done(dom.Response{}, errors.New("reset"))
	api.Do("PATCH", "/customers/3", customer{Name: "Ana"}, func(err error) {})
	s.answer(1, 503, "")
	api.Do("GET", "/customers/9", nil, func(err error) { get = err })
	s.answer(2, 404, "")
	dom.Advance(60000)
	if post == nil || !client.IsStatus(get, 404) || len(s.pending) != 3 {
		t.Fatalf("post %v, get %v, requests %d", post, get, len(s.pending))
	}
}

func TestRetryAfterATimeoutAndCancelDuringThePause(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	api.Timeout = 2 * time.Second
	api.Retry = client.Retry{Times: 1, Wait: time.Second}
	calls := 0
	cancel := api.Do("GET", "/slow", nil, func(error) { calls++ })
	dom.Advance(2000)
	if !s.pending[0].aborted || calls != 0 {
		t.Fatalf("aborted %v, calls %d", s.pending[0].aborted, calls)
	}
	cancel()
	dom.Advance(60000)
	if len(s.pending) != 1 || calls != 0 {
		t.Fatalf("after the cancel: requests %d, calls %d", len(s.pending), calls)
	}
	if dom.LiveCallbacks() != 0 {
		t.Fatalf("callbacks left: %d", dom.LiveCallbacks())
	}

	var failed error
	api.Do("GET", "/slow", nil, func(err error) { failed = err })
	dom.Advance(2000)
	dom.Advance(1000)
	dom.Advance(2000)
	var late *client.TimeoutError
	if !errors.As(failed, &late) || len(s.pending) != 3 {
		t.Fatalf("err %v, requests %d", failed, len(s.pending))
	}
}
