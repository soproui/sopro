// Package dom is Sopro's thin access layer to the browser DOM.
//
// It has two implementations with the same API, selected at build time:
//
//   - dom_js.go (js && wasm) wraps syscall/js, which both TinyGo and the
//     standard Go compiler support.
//   - dom_fake.go (every other target) is an in-memory DOM, so the layers
//     above can be tested with plain `go test`. It also offers inspection
//     helpers (HTML, Dispatch, ...) that exist only for tests.
//
// The package makes no rendering decisions and depends on no other Sopro
// package.
package dom

// Request is an HTTP request for Fetch.
type Request struct {
	Method  string      // "GET" when empty
	URL     string      // absolute, or relative to the document
	Headers [][2]string // name, value
	Body    string      // sent when non-empty
	// NoStore keeps the request away from the HTTP cache, both ways: what a
	// check of whether a server answers needs.
	NoStore bool
	// WantHeaders asks for the headers of the response, which are not read
	// otherwise.
	WantHeaders bool
}

// Response is the result of a completed Fetch. Any status is a response; an
// error means the request did not complete.
type Response struct {
	Status int
	Body   string
	// Headers are the headers of the response the page may see, with their
	// names in lower case, when the request has WantHeaders.
	Headers [][2]string
}
