// Package json reads and writes JSON with explicit, reflection-free codecs.
//
// The standard encoding/json relies on reflection, which under TinyGo adds
// about 260 KB of compressed WebAssembly to an application (see docs/adr/0004-async-data-json-and-forms.md).
// Here each type says how it is read and written:
//
//	func (c *Customer) DecodeJSON(d *json.Decoder) {
//		d.Object(func(key string) {
//			switch key {
//			case "id":
//				c.ID = d.Int()
//			case "name":
//				c.Name = d.String()
//			}
//		})
//	}
//
// Keys the function does not read are skipped. The first error stops the
// decoder: later reads return zero values and Err reports it, so call sites
// need no error handling of their own.
package json

import (
	"errors"
	"github.com/soproui/sopro/internal/num"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

// maxDepth bounds nesting so hostile input cannot exhaust the stack.
const maxDepth = 64

// Unmarshaler is a type that reads itself from a Decoder.
type Unmarshaler interface {
	DecodeJSON(d *Decoder)
}

// Unmarshal decodes data into v and reports the first error, including
// anything other than white space after the value.
func Unmarshal(data string, v Unmarshaler) error {
	d := NewDecoder(data)
	v.DecodeJSON(d)
	d.end()
	return d.err
}

// Decoder reads one JSON document.
type Decoder struct {
	data  string
	pos   int
	depth int
	err   error
}

// NewDecoder returns a decoder for data.
func NewDecoder(data string) *Decoder { return &Decoder{data: data} }

// Err returns the first error found, or nil.
func (d *Decoder) Err() error { return d.err }

func (d *Decoder) fail(msg string) {
	if d.err == nil {
		d.err = errors.New("json: " + msg + " at offset " + strconv.Itoa(d.pos))
		d.pos = len(d.data) // stop every loop
	}
}

func (d *Decoder) end() {
	d.space()
	if d.err == nil && d.pos < len(d.data) {
		d.fail("unexpected data after the value")
	}
}

func (d *Decoder) space() {
	for d.pos < len(d.data) {
		switch d.data[d.pos] {
		case ' ', '\t', '\n', '\r':
			d.pos++
		default:
			return
		}
	}
}

// peek skips white space and returns the next byte, or 0 at the end.
func (d *Decoder) peek() byte {
	d.space()
	if d.pos < len(d.data) {
		return d.data[d.pos]
	}
	return 0
}

func (d *Decoder) expect(c byte, what string) bool {
	if d.peek() != c {
		d.fail("expected " + what)
		return false
	}
	d.pos++
	return true
}

func (d *Decoder) literal(word string) bool {
	d.space()
	if len(d.data)-d.pos >= len(word) && d.data[d.pos:d.pos+len(word)] == word {
		d.pos += len(word)
		return true
	}
	return false
}

// IsObject reports whether the next value is an object, without reading
// it. Use it where a value may be either a text or a group of values.
func (d *Decoder) IsObject() bool { return d.peek() == '{' }

// IsArray reports whether the next value is an array, without reading it.
func (d *Decoder) IsArray() bool { return d.peek() == '[' }

// IsString reports whether the next value is a text, without reading it.
func (d *Decoder) IsString() bool { return d.peek() == '"' }

// Null consumes a null value if one is next and reports whether it did. Use
// it before reading an optional value.
func (d *Decoder) Null() bool { return d.literal("null") }

// Bool reads a boolean.
func (d *Decoder) Bool() bool {
	switch {
	case d.literal("true"):
		return true
	case d.literal("false"):
		return false
	}
	d.fail("expected a boolean")
	return false
}

// number returns the text of the number that is next, checked against the
// JSON grammar: -?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?
func (d *Decoder) number() string {
	d.space()
	start := d.pos
	digits := func() int {
		n := 0
		for d.pos < len(d.data) && d.data[d.pos] >= '0' && d.data[d.pos] <= '9' {
			d.pos++
			n++
		}
		return n
	}
	next := func(set string) bool {
		if d.pos < len(d.data) && (d.data[d.pos] == set[0] || d.data[d.pos] == set[1]) {
			d.pos++
			return true
		}
		return false
	}
	next("--")
	intStart := d.pos
	ok := digits() > 0 && (d.pos-intStart == 1 || d.data[intStart] != '0')
	if ok && next("..") {
		ok = digits() > 0
	}
	if ok && next("eE") {
		next("+-")
		ok = digits() > 0
	}
	if !ok {
		d.pos = start
		d.fail("expected a number")
		return ""
	}
	return d.data[start:d.pos]
}

// Int64 reads an integer. A number with a fraction or exponent is an error.
func (d *Decoder) Int64() int64 {
	text := d.number()
	if d.err != nil {
		return 0
	}
	n, ok := num.ParseInt(text)
	if !ok {
		d.pos -= len(text)
		d.fail("expected an integer")
	}
	return n
}

// Int reads an integer.
func (d *Decoder) Int() int { return int(d.Int64()) }

// Float reads a number.
func (d *Decoder) Float() float64 {
	text := d.number()
	if d.err != nil {
		return 0
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		d.pos -= len(text)
		d.fail("expected a number")
	}
	return f
}

// String reads a string.
func (d *Decoder) String() string {
	if !d.expect('"', "a string") {
		return ""
	}
	start := d.pos
	// Fast path: no escapes.
	for d.pos < len(d.data) {
		switch c := d.data[d.pos]; {
		case c == '"':
			d.pos++
			return d.data[start : d.pos-1]
		case c == '\\':
			return d.escaped(start)
		case c < 0x20:
			d.fail("control character in string")
			return ""
		}
		d.pos++
	}
	d.fail("unterminated string")
	return ""
}

func (d *Decoder) escaped(start int) string {
	buf := []byte(d.data[start:d.pos])
	for d.pos < len(d.data) {
		c := d.data[d.pos]
		d.pos++
		switch {
		case c == '"':
			return string(buf)
		case c < 0x20:
			d.pos--
			d.fail("control character in string")
			return ""
		case c != '\\':
			buf = append(buf, c)
			continue
		}
		if d.pos >= len(d.data) {
			break
		}
		e := d.data[d.pos]
		d.pos++
		switch e {
		case '"', '\\', '/':
			buf = append(buf, e)
		case 'b':
			buf = append(buf, '\b')
		case 'f':
			buf = append(buf, '\f')
		case 'n':
			buf = append(buf, '\n')
		case 'r':
			buf = append(buf, '\r')
		case 't':
			buf = append(buf, '\t')
		case 'u':
			r := d.hex4()
			if utf16.IsSurrogate(r) && d.pos+1 < len(d.data) && d.data[d.pos] == '\\' && d.data[d.pos+1] == 'u' {
				d.pos += 2
				r = utf16.DecodeRune(r, d.hex4())
			}
			buf = utf8.AppendRune(buf, r) // a lone surrogate becomes U+FFFD
		default:
			d.pos--
			d.fail("invalid escape")
			return ""
		}
	}
	d.fail("unterminated string")
	return ""
}

func (d *Decoder) hex4() rune {
	if len(d.data)-d.pos < 4 {
		d.fail("invalid \\u escape")
		return 0
	}
	var r rune
	for _, c := range []byte(d.data[d.pos : d.pos+4]) {
		switch {
		case c >= '0' && c <= '9':
			r = r<<4 | rune(c-'0')
		case c >= 'a' && c <= 'f':
			r = r<<4 | rune(c-'a'+10)
		case c >= 'A' && c <= 'F':
			r = r<<4 | rune(c-'A'+10)
		default:
			d.fail("invalid \\u escape")
			return 0
		}
	}
	d.pos += 4
	return r
}

func (d *Decoder) enter() bool {
	d.depth++
	if d.depth > maxDepth {
		d.fail("value nested too deeply")
		return false
	}
	return true
}

// Object reads an object, calling field once per member with its key. The
// function reads the value with the decoder; a value it does not read is
// skipped.
func (d *Decoder) Object(field func(key string)) {
	if !d.expect('{', "an object") || !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	if d.peek() == '}' {
		d.pos++
		return
	}
	for d.err == nil {
		key := d.String()
		if !d.expect(':', "':'") {
			return
		}
		d.space()
		before := d.pos
		field(key)
		if d.err == nil && d.pos == before {
			d.Skip()
		}
		switch d.peek() {
		case ',':
			d.pos++
		case '}':
			d.pos++
			return
		default:
			d.fail("expected ',' or '}'")
		}
	}
}

// Array reads an array, calling elem once per element. The function reads
// the element with the decoder; an element it does not read is skipped.
func (d *Decoder) Array(elem func()) {
	if !d.expect('[', "an array") || !d.enter() {
		return
	}
	defer func() { d.depth-- }()
	if d.peek() == ']' {
		d.pos++
		return
	}
	for d.err == nil {
		d.space()
		before := d.pos
		elem()
		if d.err == nil && d.pos == before {
			d.Skip()
		}
		switch d.peek() {
		case ',':
			d.pos++
		case ']':
			d.pos++
			return
		default:
			d.fail("expected ',' or ']'")
		}
	}
}

// Skip reads and discards the next value, whatever it is.
func (d *Decoder) Skip() {
	switch c := d.peek(); {
	case c == '{':
		d.Object(func(string) {})
	case c == '[':
		d.Array(func() {})
	case c == '"':
		_ = d.String()
	case c == 't' || c == 'f':
		_ = d.Bool()
	case c == 'n':
		if !d.Null() {
			d.fail("invalid value")
		}
	case c == '-' || (c >= '0' && c <= '9'):
		d.number()
	default:
		d.fail("expected a value")
	}
}

// Slice reads an array whose elements are read by elem. A null value gives
// a nil slice.
func Slice[T any](d *Decoder, elem func(d *Decoder) T) []T {
	if d.Null() {
		return nil
	}
	out := []T{}
	d.Array(func() { out = append(out, elem(d)) })
	return out
}

// SliceOf reads an array of a type that implements Unmarshaler on its
// pointer, which is the usual case for structs.
func SliceOf[T any, P interface {
	*T
	Unmarshaler
}](d *Decoder) []T {
	return Slice(d, func(d *Decoder) T {
		var v T
		P(&v).DecodeJSON(d)
		return v
	})
}
