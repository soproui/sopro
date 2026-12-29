// Package client talks to HTTP APIs from a Sopro application: typed JSON
// requests with cancellation, a timeout and typed errors; Resource, a
// reactive value that tracks an asynchronous load; and files, sent with
// progress and downloaded.
//
// Nothing here needs goroutines. A request takes a callback and returns a
// function that cancels it; Resource turns that into signals.
package client

import (
	"strconv"
	"strings"
	"time"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/internal/urlenc"
	"github.com/soproui/sopro/json"
	"github.com/soproui/sopro/reactive"
)

// Client holds what is common to the requests of one API.
type Client struct {
	// BaseURL is prefixed to every path, e.g. "/api" or "https://api.example.com".
	BaseURL string
	// OnRequest, when set, can change a request before it is sent, for
	// instance to add an Authorization header.
	OnRequest func(req *dom.Request)
	// OnError, when set, sees every request that fails, before the caller's
	// callback and never for a canceled request. It is the place for what is
	// common to all of them, such as going to the login page on a 401.
	OnError func(err error)
	// OnResponse, when set, sees the status and the headers of every answer,
	// whatever the status, before the caller's callback: a new token, how
	// many requests are left, the version of the server. Files sent and
	// downloaded are not among them, nor are streams of events.
	OnResponse func(status int, h Headers)
	// Timeout, when set, is how long a request may take. One that takes
	// longer is aborted and fails with a TimeoutError. An upload is given
	// this long without sending anything, not this long as a whole.
	Timeout time.Duration
	// Retry, when set, sends again a request that got no answer. See Retry
	// for which requests those are.
	Retry Retry

	// waiting counts the requests on their way, once Busy was asked for.
	waiting *reactive.Signal[int]
	busy    reactive.Value[bool]
}

// Retry is how a client insists. A request is sent again when the network
// failed, the Timeout passed, or the server answered 502, 503 or 504, and
// only when sending it twice does what sending it once does: GET, HEAD,
// OPTIONS, PUT and DELETE. A POST or a PATCH is never sent again, since the
// first one may have been done; neither is a file.
type Retry struct {
	// Times is how many more times a request is sent, at most.
	Times int
	// Wait is the pause before the first of them, doubled before each of
	// the next ones. Half a second when zero.
	Wait time.Duration
}

// Form is a body sent the way an HTML form sends its fields
// (application/x-www-form-urlencoded), for the APIs that take that:
//
//	api.Do("POST", "/token", client.Form{{"user", name}, {"password", word}}, done)
type Form [][2]string

// EncodeJSON lets a Form go where a body goes. It is sent as a form, never
// as this.
func (f Form) EncodeJSON(e *json.Encoder) {
	e.Object(func() {
		for _, field := range f {
			e.Key(field[0]).String(field[1])
		}
	})
}

func (f Form) encode() string {
	var b []byte
	for i, field := range f {
		if i > 0 {
			b = append(b, '&')
		}
		b = append(append(append(b, urlenc.Escape(field[0])...), '='), urlenc.Escape(field[1])...)
	}
	return string(b)
}

// Headers are the headers of a response that the page may see: all of them
// from the origin of the page, and from another origin the ones it exposes.
type Headers [][2]string

// Get returns the value of a header, whatever the case of name, or "".
func (h Headers) Get(name string) string {
	for _, pair := range h {
		if strings.EqualFold(pair[0], name) {
			return pair[1]
		}
	}
	return ""
}

// New returns a client for the API at baseURL.
func New(baseURL string) *Client {
	return &Client{BaseURL: strings.TrimRight(baseURL, "/")}
}

// StatusError is a response with a status outside 2xx.
//
// When the body is a JSON object of the form
//
//	{"message": "...", "fields": {"email": "already in use"}}
//
// Message and Fields are filled from it; ui.Form shows Fields next to the
// matching inputs. The form many frameworks answer with is read too, where
// each field has a list and the first message of each is the one kept:
//
//	{"message": "...", "errors": {"email": ["already in use"]}}
type StatusError struct {
	Status  int
	Body    string
	Message string
	Fields  []FieldError
}

// FieldError is a server-side validation message for one field.
type FieldError struct{ Field, Message string }

func (e *StatusError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return "request failed with status " + strconv.Itoa(e.Status)
}

// FieldErrors implements the interface ui.Form looks for in a submit error.
func (e *StatusError) FieldErrors() map[string]string {
	if len(e.Fields) == 0 {
		return nil
	}
	m := make(map[string]string, len(e.Fields))
	for _, f := range e.Fields {
		m[f.Field] = f.Message
	}
	return m
}

// DecodeJSON implements json.Unmarshaler.
func (e *StatusError) DecodeJSON(d *json.Decoder) {
	d.Object(func(key string) {
		switch key {
		case "message":
			e.Message = d.String()
		case "fields":
			d.Object(func(field string) {
				e.Fields = append(e.Fields, FieldError{field, d.String()})
			})
		case "errors":
			if !d.IsObject() {
				d.Skip()
				return
			}
			d.Object(func(field string) {
				message := ""
				first := func() {
					if message == "" && d.IsString() {
						message = d.String()
					} else {
						d.Skip()
					}
				}
				if d.IsArray() {
					d.Array(first)
				} else {
					first()
				}
				if message != "" {
					e.Fields = append(e.Fields, FieldError{field, message})
				}
			})
		}
	})
}

// NetworkError means the request did not complete: the server is
// unreachable, the connection dropped or the browser blocked it.
type NetworkError struct{ Cause error }

func (e *NetworkError) Error() string { return "network error: " + e.Cause.Error() }
func (e *NetworkError) Unwrap() error { return e.Cause }

// TimeoutError means the request took longer than the client's Timeout and
// was aborted. Whether the server acted on it is not known.
type TimeoutError struct{ After time.Duration }

func (e *TimeoutError) Error() string {
	return "no answer after " + strconv.Itoa(int(e.After/time.Millisecond)) + " ms"
}

// DecodeError means the server answered 2xx with a body that is not the
// expected JSON.
type DecodeError struct{ Cause error }

func (e *DecodeError) Error() string { return "invalid response: " + e.Cause.Error() }
func (e *DecodeError) Unwrap() error { return e.Cause }

// IsStatus reports whether err is a StatusError with the given status.
func IsStatus(err error, status int) bool {
	e, ok := err.(*StatusError)
	return ok && e.Status == status
}

// Do sends a request and ignores the response body. body may be nil.
//
// done is called exactly once, unless the returned cancel function is called
// first: after cancel, done is never called.
func (c *Client) Do(method, path string, body json.Marshaler, done func(error)) (cancel func()) {
	return c.send(method, path, body, func(_ string, err error) { done(err) })
}

// Head asks for the headers of path without its body: whether something is
// there, how large it is, when it changed.
//
//	api.Head("/reports/sales.pdf", func(h client.Headers, err error) {
//		size := h.Get("Content-Length")
//	})
func (c *Client) Head(path string, done func(Headers, error)) (cancel func()) {
	return c.headers("HEAD", path, done)
}

// Options asks the server what may be done with path; the answer is
// usually in the Allow header.
func (c *Client) Options(path string, done func(Headers, error)) (cancel func()) {
	return c.headers("OPTIONS", path, done)
}

func (c *Client) headers(method, path string, done func(Headers, error)) (cancel func()) {
	// The call exists before it is sent: an answer may come at once.
	var k *call
	k = c.prepare(method, path, nil, true, func(_ string, err error) { done(Headers(k.headers), err) })
	k.send()
	return k.cancel
}

func (c *Client) send(method, path string, body json.Marshaler, done func(body string, err error)) (cancel func()) {
	k := c.prepare(method, path, body, false, done)
	k.send()
	return k.cancel
}

// undecoded is the error of an answer that is not what was expected, which
// OnError sees as it sees every other.
func (c *Client) undecoded(err error) error {
	err = &DecodeError{err}
	if c.OnError != nil {
		c.OnError(err)
	}
	return err
}

func (c *Client) prepare(method, path string, body json.Marshaler, headers bool, done func(body string, err error)) *call {
	req := c.request(method, path)
	req.WantHeaders = headers || c.OnResponse != nil
	if form, ok := body.(Form); ok {
		req.Body = form.encode()
		req.Headers = append(req.Headers, [2]string{"Content-Type", "application/x-www-form-urlencoded"})
	} else if body != nil {
		req.Body = json.Marshal(body)
		req.Headers = append(req.Headers, [2]string{"Content-Type", "application/json"})
	}
	if c.OnRequest != nil {
		c.OnRequest(&req)
	}
	k := &call{client: c, done: done}
	switch method {
	case "GET", "HEAD", "OPTIONS", "PUT", "DELETE":
		k.left = c.Retry.Times
	}
	k.send = func() {
		if k.over {
			return // canceled while it waited to try again
		}
		k.wait()
		k.answered = false
		// An answer that came at once has already said what stops what
		// comes next, a new try for instance: that is not overwritten.
		if abort := dom.Fetch(req, k.answer); !k.answered {
			k.abort = abort
		}
	}
	return k
}

func (c *Client) request(method, path string) dom.Request {
	return dom.Request{
		Method:  method,
		URL:     c.BaseURL + path,
		Headers: [][2]string{{"Accept", "application/json"}},
	}
}

// Busy is true while a request of the client is on its way, files included:
// for a bar that says the page is waiting, such as the one of
// admin.AppBar. A stream of events is not a request that ends, and is not
// counted.
func (c *Client) Busy() reactive.Value[bool] {
	if c.waiting == nil {
		c.waiting = reactive.NewSignal(0)
		c.busy = reactive.NewComputed(nil, func() bool { return c.waiting.Get() > 0 }, c.waiting)
	}
	return c.busy
}

// call is one request under the rules of its client: it ends once, with
// the answer, the timeout or a cancel, whichever comes first.
type call struct {
	client *Client
	done   func(body string, err error)
	abort  func()
	stop   func() // the timeout
	over   bool

	answered bool   // the request sent last has its answer
	send     func() // sends it again
	left     int    // how many more times it may be sent
	sent     int    // how many times it was sent again
	headers  [][2]string
	counted  bool // among the ones Busy looks at
	file     bool // a file sent or downloaded, whose headers are not read
}

// wait starts the time the request has, again when it had started.
func (k *call) wait() {
	if n := k.client.waiting; n != nil && !k.counted {
		k.counted = true
		n.Set(n.Get() + 1)
	}
	if k.stop != nil {
		k.stop()
	}
	if after := k.client.Timeout; after > 0 && !k.over {
		k.stop = dom.SetTimeout(int(after/time.Millisecond), func() {
			k.stop = nil
			k.abort()
			k.fail(&TimeoutError{after})
		})
	}
}

func (k *call) answer(res dom.Response, err error) {
	k.answered = true
	if see := k.client.OnResponse; see != nil && err == nil && !k.over && !k.file {
		see(res.Status, Headers(res.Headers))
	}
	switch {
	case err != nil:
		k.fail(&NetworkError{err})
	case res.Status < 200 || res.Status > 299:
		se := &StatusError{Status: res.Status, Body: res.Body}
		if strings.HasPrefix(strings.TrimSpace(res.Body), "{") {
			parsed := *se
			if json.Unmarshal(res.Body, &parsed) == nil {
				se = &parsed
			}
		}
		if res.Status >= 502 && res.Status <= 504 {
			k.fail(se)
		} else {
			k.end("", se)
		}
	default:
		k.headers = res.Headers
		k.end(res.Body, nil)
	}
}

// finish marks the request as over.
func (k *call) finish() {
	k.over = true
	if k.counted {
		k.counted = false
		k.client.waiting.Set(k.client.waiting.Get() - 1)
	}
}

// fail ends the request with an error that another try may not meet, or
// tries again when the client insists and the request may be repeated.
func (k *call) fail(err error) {
	if k.left == 0 || k.over {
		k.end("", err)
		return
	}
	k.left--
	if k.stop != nil {
		k.stop()
		k.stop = nil
	}
	pause := k.client.Retry.Wait
	if pause <= 0 {
		pause = 500 * time.Millisecond
	}
	pause <<= k.sent
	k.sent++
	k.abort = dom.SetTimeout(int(pause/time.Millisecond), k.send)
}

func (k *call) end(body string, err error) {
	if k.over {
		return
	}
	k.finish()
	if k.stop != nil {
		k.stop()
	}
	if err != nil && k.client.OnError != nil {
		k.client.OnError(err)
	}
	k.done(body, err)
}

func (k *call) cancel() {
	if !k.over {
		k.finish()
		if k.stop != nil {
			k.stop()
		}
		k.abort()
	}
}

// Get requests path and decodes the JSON response into a T:
//
//	client.Get(api, "/customers/3", func(c Customer, err error) { ... })
func Get[T any, P interface {
	*T
	json.Unmarshaler
}](c *Client, path string, done func(T, error)) (cancel func()) {
	return Send[T, P](c, "GET", path, nil, done)
}

// Send sends body (which may be nil) with the given method and decodes the
// JSON response into a T. An empty 2xx response yields the zero T.
func Send[T any, P interface {
	*T
	json.Unmarshaler
}](c *Client, method, path string, body json.Marshaler, done func(T, error)) (cancel func()) {
	return c.send(method, path, body, func(text string, err error) {
		var v T
		if err == nil && strings.TrimSpace(text) != "" {
			if derr := json.Unmarshal(text, P(&v)); derr != nil {
				var zero T
				v, err = zero, c.undecoded(derr)
			}
		}
		done(v, err)
	})
}
