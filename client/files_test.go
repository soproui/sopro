package client_test

import (
	"testing"
	"time"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

func TestTimeout(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	api.Timeout = 2 * time.Second
	var seen []error
	api.OnError = func(err error) { seen = append(seen, err) }

	// An answer in time: nothing is left behind.
	var err error
	calls := 0
	api.Do("GET", "/fast", nil, func(e error) { err = e; calls++ })
	dom.Advance(1999)
	s.answer(0, 204, "")
	dom.Advance(5000)
	if calls != 1 || err != nil || s.aborted != 0 || dom.LiveCallbacks() != 0 {
		t.Fatalf("in time: calls=%d err=%v aborted=%d callbacks=%d", calls, err, s.aborted, dom.LiveCallbacks())
	}

	// No answer: the request is aborted and fails once.
	calls = 0
	api.Do("GET", "/slow", nil, func(e error) { err = e; calls++ })
	dom.Advance(1999)
	if calls != 0 {
		t.Fatal("failed before its time")
	}
	dom.Advance(1)
	late, ok := err.(*client.TimeoutError)
	if calls != 1 || !ok || late.After != 2*time.Second || late.Error() != "no answer after 2000 ms" {
		t.Fatalf("calls=%d err=%#v", calls, err)
	}
	if !s.pending[1].aborted || len(seen) != 1 || seen[0] != err {
		t.Fatalf("aborted=%v OnError saw %v", s.pending[1].aborted, seen)
	}

	// A canceled request does not time out.
	calls = 0
	cancel := api.Do("GET", "/gone", nil, func(error) { calls++ })
	cancel()
	dom.Advance(5000)
	if calls != 0 || len(seen) != 1 || dom.LiveCallbacks() != 0 {
		t.Fatalf("after cancel: calls=%d seen=%d callbacks=%d", calls, len(seen), dom.LiveCallbacks())
	}

	// Without a timeout a request waits for as long as it takes.
	api.Timeout = 0
	api.Do("GET", "/patient", nil, func(error) { calls++ })
	dom.Advance(3600_000)
	if calls != 0 || s.pending[3].aborted {
		t.Fatal("a client without Timeout gave up")
	}
}

func TestUpload(t *testing.T) {
	newServer(t)
	api := client.New("/api")
	api.OnRequest = func(req *dom.Request) {
		req.Headers = append(req.Headers, [2]string{"Authorization", "Bearer x"})
	}
	file := dom.NewFile("contract.pdf", "application/pdf", "0123456789")

	var got customer
	var err error
	calls := 0
	up := client.UploadTo(api, "/customers/7/files", file, func(c customer, e error) { got, err, calls = c, e, calls+1 }).
		Field("kind", "contract")
	var shown []int
	reactive.NewEffect(nil, func() { shown = append(shown, up.Progress().Get()) }, up.Progress())

	if len(dom.Uploads()) != 0 {
		t.Fatal("the form left before Field could be called")
	}
	dom.Advance(0)
	sent := dom.Uploads()[0]
	if sent.Request.Method != "POST" || sent.Request.URL != "/api/customers/7/files" || sent.Request.Body != "" {
		t.Fatalf("request = %+v", sent.Request)
	}
	if len(sent.Request.Headers) != 2 || sent.Request.Headers[1][0] != "Authorization" {
		t.Fatalf("headers = %v", sent.Request.Headers)
	}
	if sent.Name != "file" || sent.File.Name() != "contract.pdf" || sent.File.Size() != 10 ||
		len(sent.Fields) != 1 || sent.Fields[0] != [2]string{"kind", "contract"} {
		t.Fatalf("form: name=%q file=%+v fields=%v", sent.Name, sent.File, sent.Fields)
	}

	sent.Progress(3, 10)
	sent.Progress(3, 10) // the same amount tells nobody
	sent.Progress(9, 10)
	if calls != 0 {
		t.Fatal("done before the answer")
	}
	sent.Done(dom.Response{Status: 201, Body: `{"id":4,"name":"contract.pdf"}`}, nil)
	if calls != 1 || err != nil || got.ID != 4 {
		t.Fatalf("calls=%d err=%v got=%+v", calls, err, got)
	}
	if want := []int{0, 30, 90, 100}; len(shown) != 4 || shown[1] != want[1] || shown[2] != want[2] || shown[3] != want[3] {
		t.Fatalf("progress shown = %v, want %v", shown, want)
	}
	up.Cancel() // nothing left to stop
	if sent.Aborted || dom.LiveCallbacks() != 0 {
		t.Fatalf("after the end: aborted=%v callbacks=%d", sent.Aborted, dom.LiveCallbacks())
	}
}

func TestUploadFailsCancelsAndTimesOut(t *testing.T) {
	newServer(t)
	api := client.New("/api")
	api.Timeout = time.Second
	var seen []error
	api.OnError = func(err error) { seen = append(seen, err) }
	file := dom.NewFile("big.bin", "", "0123456789")

	// The server refuses it.
	var err error
	calls := 0
	done := func(e error) { err = e; calls++ }
	up := client.Upload(api, "/files", file, done)
	dom.Advance(0)
	dom.Uploads()[0].Done(dom.Response{Status: 413, Body: `{"message":"too large"}`}, nil)
	if calls != 1 || !client.IsStatus(err, 413) || err.Error() != "too large" || up.Progress().Get() != 0 || len(seen) != 1 {
		t.Fatalf("calls=%d err=%v progress=%d seen=%d", calls, err, up.Progress(), len(seen))
	}

	// Canceled before it started: nothing is sent.
	calls = 0
	client.Upload(api, "/files", file, done).Cancel()
	dom.Advance(0)
	if len(dom.Uploads()) != 1 || calls != 0 {
		t.Fatalf("uploads=%d calls=%d", len(dom.Uploads()), calls)
	}

	// Canceled on its way: aborted, and silent from then on.
	up = client.Upload(api, "/files", file, done)
	dom.Advance(0)
	up.Cancel()
	dom.Advance(5000)
	if !dom.Uploads()[1].Aborted || calls != 0 || len(seen) != 1 || dom.LiveCallbacks() != 0 {
		t.Fatalf("aborted=%v calls=%d seen=%d callbacks=%d", dom.Uploads()[1].Aborted, calls, len(seen), dom.LiveCallbacks())
	}

	// The time is for a silence, not for the whole file: one that keeps
	// moving goes on, one that stops is given up.
	up = client.Upload(api, "/files", file, done)
	dom.Advance(0)
	sent := dom.Uploads()[2]
	for i := int64(1); i <= 5; i++ {
		dom.Advance(900)
		sent.Progress(i, 10)
	}
	if calls != 0 || sent.Aborted {
		t.Fatal("given up while it was moving")
	}
	dom.Advance(1000)
	if _, late := err.(*client.TimeoutError); calls != 1 || !late || !sent.Aborted || up.Progress().Get() != 50 {
		t.Fatalf("calls=%d err=%v aborted=%v progress=%d", calls, err, sent.Aborted, up.Progress().Get())
	}
	if dom.LiveCallbacks() != 0 {
		t.Fatalf("%d callbacks left", dom.LiveCallbacks())
	}
}

func TestDownload(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	api.Timeout = time.Second
	api.OnRequest = func(req *dom.Request) {
		req.Headers = append(req.Headers, [2]string{"Authorization", "Bearer x"})
	}

	var err error
	calls := 0
	done := func(e error) { err = e; calls++ }
	client.Download(api, "/reports/sales.pdf", "vendas.pdf", done)
	req := s.pending[0].req
	if req.Method != "GET" || req.URL != "/api/reports/sales.pdf" || len(req.Headers) != 1 || req.Headers[0][0] != "Authorization" {
		t.Fatalf("request = %+v", req)
	}
	s.answer(0, 200, "%PDF")
	files := dom.Downloads()
	if calls != 1 || err != nil || len(files) != 1 || files[0].Name != "vendas.pdf" || files[0].Content != "%PDF" {
		t.Fatalf("calls=%d err=%v files=%+v", calls, err, files)
	}

	// What the server refuses is an error with its message, not a file.
	client.Download(api, "/reports/secret.pdf", "secret.pdf", done)
	s.answer(1, 403, `{"message":"not yours"}`)
	if calls != 2 || !client.IsStatus(err, 403) || err.Error() != "not yours" || len(dom.Downloads()) != 1 {
		t.Fatalf("calls=%d err=%v files=%d", calls, err, len(dom.Downloads()))
	}

	// Cancel and timeout, as any request.
	client.Download(api, "/reports/a.pdf", "a.pdf", done)()
	client.Download(api, "/reports/b.pdf", "b.pdf", done)
	dom.Advance(1000)
	if _, late := err.(*client.TimeoutError); calls != 3 || !late || !s.pending[2].aborted || !s.pending[3].aborted {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
	if dom.LiveCallbacks() != 0 {
		t.Fatalf("%d callbacks left", dom.LiveCallbacks())
	}
}
