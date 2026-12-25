package client_test

import (
	"errors"
	"testing"

	"github.com/soproui/sopro/client"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/json"
	"github.com/soproui/sopro/reactive"
)

type customer struct {
	ID   int
	Name string
}

func (c *customer) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "id":
			c.ID = d.Int()
		case "name":
			c.Name = d.String()
		}
	})
}

func (c customer) EncodeJSON(e *json.Encoder) {
	e.Object(func() {
		e.Key("id").Int(c.ID)
		e.Key("name").String(c.Name)
	})
}

// server is a fake network: requests wait until the test answers them.
type server struct {
	pending []*call
	aborted int
}

type call struct {
	req     dom.Request
	done    func(dom.Response, error)
	aborted bool
}

func newServer(t *testing.T) *server {
	t.Helper()
	dom.Reset()
	s := &server{}
	dom.SetFetch(func(req dom.Request, done func(dom.Response, error)) func() {
		c := &call{req: req, done: done}
		s.pending = append(s.pending, c)
		return func() { c.aborted = true; s.aborted++ }
	})
	return s
}

func (s *server) answer(i, status int, body string) {
	c := s.pending[i]
	if !c.aborted { // the browser never calls back an aborted request
		c.done(dom.Response{Status: status, Body: body}, nil)
	}
}

func TestGetDecodesAndSendsHeaders(t *testing.T) {
	s := newServer(t)
	api := client.New("/api/")
	api.OnRequest = func(req *dom.Request) {
		req.Headers = append(req.Headers, [2]string{"Authorization", "Bearer x"})
	}
	var got customer
	var gotErr error
	client.Get(api, "/customers/3", func(c customer, err error) { got, gotErr = c, err })
	req := s.pending[0].req
	if req.URL != "/api/customers/3" || req.Method != "GET" || req.Body != "" {
		t.Fatalf("request = %+v", req)
	}
	if len(req.Headers) != 2 || req.Headers[0] != [2]string{"Accept", "application/json"} || req.Headers[1][0] != "Authorization" {
		t.Fatalf("headers = %v", req.Headers)
	}
	s.answer(0, 200, `{"id":3,"name":"Ana","extra":[1,2]}`)
	if gotErr != nil || got != (customer{3, "Ana"}) {
		t.Fatalf("got %+v, %v", got, gotErr)
	}
}

func TestSendBodyAndErrors(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	var got customer
	var gotErr error
	done := func(c customer, err error) { got, gotErr = c, err }

	client.Send(api, "POST", "/customers", customer{0, `A "b"`}, done)
	req := s.pending[0].req
	if req.Body != `{"id":0,"name":"A \"b\""}` || req.Headers[1] != [2]string{"Content-Type", "application/json"} {
		t.Fatalf("request = %+v", req)
	}
	s.answer(0, 422, `{"message":"Invalid data","fields":{"name":"too short","email":"taken"}}`)
	var se *client.StatusError
	if !errors.As(gotErr, &se) || se.Status != 422 || se.Error() != "Invalid data" ||
		se.FieldErrors()["email"] != "taken" || len(se.Fields) != 2 || !client.IsStatus(gotErr, 422) {
		t.Fatalf("status error = %#v", gotErr)
	}
	if got != (customer{}) {
		t.Fatalf("value on error = %+v", got)
	}

	client.Get(api, "/x", done)
	s.answer(1, 500, "<html>boom</html>")
	if !errors.As(gotErr, &se) || se.Body != "<html>boom</html>" || se.Error() != "request failed with status 500" || se.FieldErrors() != nil {
		t.Fatalf("plain status error = %#v", gotErr)
	}

	client.Get(api, "/x", done)
	s.pending[2].done(dom.Response{}, errors.New("Failed to fetch"))
	var ne *client.NetworkError
	if !errors.As(gotErr, &ne) || ne.Error() != "network error: Failed to fetch" {
		t.Fatalf("network error = %#v", gotErr)
	}

	client.Get(api, "/x", done)
	s.answer(3, 200, `{"id":"three"}`)
	var de *client.DecodeError
	if !errors.As(gotErr, &de) || got != (customer{}) {
		t.Fatalf("decode error = %#v, value %+v", gotErr, got)
	}

	client.Send(api, "PUT", "/x", nil, done)
	s.answer(4, 204, "")
	if gotErr != nil || got != (customer{}) || s.pending[4].req.Body != "" {
		t.Fatalf("empty response: %+v, %v", got, gotErr)
	}

	var doErr error = errors.New("unset")
	api.Do("DELETE", "/customers/3", nil, func(err error) { doErr = err })
	s.answer(5, 204, "")
	if doErr != nil || s.pending[5].req.Method != "DELETE" {
		t.Fatalf("Do: %v", doErr)
	}
}

func TestCancelSilencesTheCallback(t *testing.T) {
	s := newServer(t)
	called := false
	cancel := client.Get(client.New(""), "/slow", func(customer, error) { called = true })
	cancel()
	cancel()
	if s.aborted != 1 {
		t.Fatalf("aborted = %d, want 1", s.aborted)
	}
	// Even a transport that answers after the abort must not get through.
	s.pending[0].done(dom.Response{Status: 200, Body: `{}`}, nil)
	if called {
		t.Fatal("done was called after cancel")
	}
}

func TestResource(t *testing.T) {
	s := newServer(t)
	api := client.New("")
	sc := reactive.NewScope()
	id := reactive.NewSignal(1)
	r := client.NewResource(sc, func(done func(customer, error)) func() {
		return client.Get(api, "/c/"+string(rune('0'+id.Get())), done)
	}, id)

	var states []client.State
	reactive.NewEffect(sc, func() { states = append(states, r.State().Get()) }, r.State())
	renders := 0
	reactive.NewEffect(sc, func() { renders++ }, r.Data())

	if r.State().Get() != client.Loading || len(s.pending) != 1 {
		t.Fatalf("initial state %v with %d requests", r.State().Get(), len(s.pending))
	}
	s.answer(0, 200, `{"id":1,"name":"Ana"}`)
	if r.State().Get() != client.Ready || r.Data().Get().Name != "Ana" || renders != 2 {
		t.Fatalf("after load: %v %+v renders=%d", r.State().Get(), r.Data().Get(), renders)
	}

	// Two quick changes: the first request is canceled, and even if its
	// response arrives late and last it is discarded.
	id.Set(2)
	id.Set(3)
	if len(s.pending) != 3 || !s.pending[1].aborted || s.pending[2].aborted {
		t.Fatalf("requests: %d, aborted %d", len(s.pending), s.aborted)
	}
	if r.Data().Get().Name != "Ana" {
		t.Fatal("previous data must stay while loading")
	}
	s.answer(2, 200, `{"id":3,"name":"Caio"}`)
	s.pending[1].done(dom.Response{Status: 200, Body: `{"id":2,"name":"Bia"}`}, nil)
	if r.Data().Get().Name != "Caio" || r.State().Get() != client.Ready {
		t.Fatalf("out-of-order response won: %+v", r.Data().Get())
	}

	r.Reload()
	s.answer(3, 500, "")
	if r.State().Get() != client.Failed || !client.IsStatus(r.Err(), 500) || r.Data().Get().Name != "Caio" {
		t.Fatalf("after failure: %v %v", r.State().Get(), r.Err())
	}
	r.Reload()
	if r.Err() != nil || r.State().Get() != client.Loading {
		t.Fatal("Reload must clear the error")
	}
	r.Set(customer{9, "Local"})
	if !s.pending[4].aborted || r.State().Get() != client.Ready || r.Data().Get().ID != 9 {
		t.Fatal("Set must cancel the load and become Ready")
	}

	want := []client.State{client.Loading, client.Ready, client.Loading, client.Ready,
		client.Loading, client.Failed, client.Loading, client.Ready}
	if len(states) != len(want) {
		t.Fatalf("states = %v, want %v", states, want)
	}
	for i := range want {
		if states[i] != want[i] {
			t.Fatalf("states = %v, want %v", states, want)
		}
	}

	// Disposing the scope cancels the request in flight and detaches.
	r.Reload()
	sc.Dispose()
	if !s.pending[5].aborted || id.Observers() != 0 {
		t.Fatalf("after dispose: aborted=%v observers=%d", s.pending[5].aborted, id.Observers())
	}
	id.Set(4)
	r.Reload()
	if len(s.pending) != 6 {
		t.Fatal("a closed resource must not load")
	}
}

func TestResourceWithSynchronousLoader(t *testing.T) {
	dom.Reset()
	n := 0
	r := client.NewResource(nil, func(done func(int, error)) func() {
		n++
		done(n, nil)
		return func() { t.Error("cancel called for a settled load") }
	})
	r.Reload()
	if r.Data().Get() != 2 || r.State().Get() != client.Ready {
		t.Fatalf("data = %d, state = %v", r.Data().Get(), r.State().Get())
	}
	r.Close()
}

func TestPageAndQuery(t *testing.T) {
	var p client.Page[customer]
	err := json.Unmarshal(`{"items":[{"id":1,"name":"Ana"},{"id":2,"name":"Bia"}],"total":21,"page":2,"page_size":10}`, &p)
	if err != nil || len(p.Items) != 2 || p.Items[1].Name != "Bia" || p.Total != 21 || p.Page != 2 || p.Pages() != 3 {
		t.Fatalf("page = %+v, %v", p, err)
	}
	if client.PageCount(0, 10) != 1 || client.PageCount(10, 10) != 1 || client.PageCount(11, 10) != 2 || client.PageCount(5, 0) != 1 {
		t.Fatal("PageCount")
	}

	q := client.Query{Page: 2, PageSize: 10, Search: "ana & co", Sort: "name", Desc: true}
	enc := q.Encode()
	if enc != "page=2&page_size=10&q=ana%20%26%20co&sort=name&order=desc" {
		t.Fatalf("Encode = %q", enc)
	}
	if got := client.ParseQuery(enc); got != q {
		t.Fatalf("ParseQuery = %+v", got)
	}
	if (client.Query{Page: 1, Desc: true}).Encode() != "" {
		t.Fatal("zero query must encode to nothing")
	}
	if got := client.ParseQuery("page=-3&page_size=x"); got != (client.Query{}) {
		t.Fatalf("invalid numbers: %+v", got)
	}
}

func TestOnErrorSeesFailuresButNotCancellations(t *testing.T) {
	s := newServer(t)
	api := client.New("/api")
	var seen, delivered []string
	api.OnError = func(err error) { seen = append(seen, err.Error()) }
	done := func(_ customer, err error) {
		if err != nil {
			// The hook runs first, so it can act before the caller reacts.
			delivered = append(delivered, seen[len(seen)-1])
		}
	}

	client.Get(api, "/a", done)
	s.answer(0, 401, `{"message":"Sign in first"}`)
	client.Get(api, "/b", done)
	s.pending[1].done(dom.Response{}, errors.New("offline"))
	client.Get(api, "/c", done)
	s.answer(2, 200, `{"id":1}`)
	cancel := client.Get(api, "/d", done)
	cancel()
	s.answer(3, 500, "")

	want := []string{"Sign in first", "network error: offline"}
	if len(seen) != 2 || seen[0] != want[0] || seen[1] != want[1] || len(delivered) != 2 || delivered[1] != want[1] {
		t.Fatalf("seen = %q, delivered = %q", seen, delivered)
	}
}
