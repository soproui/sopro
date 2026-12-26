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
	"github.com/soproui/sopro/json"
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
	// Timeout, when set, is how long a request may take. One that takes
	// longer is aborted and fails with a TimeoutError. An upload is given
	// this long without sending anything, not this long as a whole.
	Timeout time.Duration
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
// matching inputs.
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

func (c *Client) send(method, path string, body json.Marshaler, done func(body string, err error)) (cancel func()) {
	req := c.request(method, path)
	if body != nil {
		req.Body = json.Marshal(body)
		req.Headers = append(req.Headers, [2]string{"Content-Type", "application/json"})
	}
	if c.OnRequest != nil {
		c.OnRequest(&req)
	}
	k := &call{client: c, done: done}
	k.wait()
	k.abort = dom.Fetch(req, k.answer)
	return k.cancel
}

func (c *Client) request(method, path string) dom.Request {
	return dom.Request{
		Method:  method,
		URL:     c.BaseURL + path,
		Headers: [][2]string{{"Accept", "application/json"}},
	}
}

// call is one request under the rules of its client: it ends once, with
// the answer, the timeout or a cancel, whichever comes first.
type call struct {
	client *Client
	done   func(body string, err error)
	abort  func()
	stop   func() // the timeout
	over   bool
}

// wait starts the time the request has, again when it had started.
func (k *call) wait() {
	if k.stop != nil {
		k.stop()
	}
	if after := k.client.Timeout; after > 0 && !k.over {
		k.stop = dom.SetTimeout(int(after/time.Millisecond), func() {
			k.stop = nil
			k.abort()
			k.end("", &TimeoutError{after})
		})
	}
}

func (k *call) answer(res dom.Response, err error) {
	switch {
	case err != nil:
		k.end("", &NetworkError{err})
	case res.Status < 200 || res.Status > 299:
		se := &StatusError{Status: res.Status, Body: res.Body}
		if strings.HasPrefix(strings.TrimSpace(res.Body), "{") {
			parsed := *se
			if json.Unmarshal(res.Body, &parsed) == nil {
				se = &parsed
			}
		}
		k.end("", se)
	default:
		k.end(res.Body, nil)
	}
}

func (k *call) end(body string, err error) {
	if k.over {
		return
	}
	k.over = true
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
		k.over = true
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
				v, err = zero, &DecodeError{derr}
			}
		}
		done(v, err)
	})
}
