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

import "strings"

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

// ErrEncoding is the error of File.Text and File.TextAs when the content is
// not text in that encoding.
var ErrEncoding error = encodingError{}

type encodingError struct{}

func (encodingError) Error() string { return "the file is not text in that encoding" }

// cookieIn finds a cookie in the text a browser gives with all of them and
// undoes the percent encoding of its value.
func cookieIn(all, name string) (string, bool) {
	for all != "" {
		var pair string
		pair, all, _ = strings.Cut(all, ";")
		k, v, _ := strings.Cut(strings.TrimSpace(pair), "=")
		if k != name {
			continue
		}
		var out []byte
		for i := 0; i < len(v); i++ {
			if v[i] == '%' && i+2 < len(v) {
				hi, lo := hexDigit(v[i+1]), hexDigit(v[i+2])
				if hi >= 0 && lo >= 0 {
					out = append(out, byte(hi<<4|lo))
					i += 2
					continue
				}
			}
			out = append(out, v[i])
		}
		return string(out), true
	}
	return "", false
}

func hexDigit(c byte) int { return strings.IndexByte("0123456789abcdef", c|0x20) }

// isoTime makes a time written by a server one that every browser reads the
// same way: a space between date and time becomes the T of the standard, and
// a date alone is a day where the user is, not one in Greenwich.
func isoTime(text string) string {
	text = strings.TrimSpace(text)
	if len(text) == len("2006-01-02") {
		return text + "T00:00:00"
	}
	if len(text) > 10 && text[10] == ' ' {
		return text[:10] + "T" + text[11:]
	}
	return text
}
