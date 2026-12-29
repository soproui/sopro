package json

import (
	"slices"
	"strconv"
)

// Marshaler is a type that writes itself to an Encoder.
type Marshaler interface {
	EncodeJSON(e *Encoder)
}

// Marshal encodes v.
func Marshal(v Marshaler) string {
	var e Encoder
	v.EncodeJSON(&e)
	return string(e.buf)
}

// Encoder writes one JSON document. The zero value is ready to use.
//
//	func (c Customer) EncodeJSON(e *json.Encoder) {
//		e.Object(func() {
//			e.Key("id").Int(c.ID)
//			e.Key("name").String(c.Name)
//		})
//	}
type Encoder struct {
	buf      []byte
	comma    bool // a separator is needed before the next element
	afterKey bool // the next value follows a key, so it needs no separator
}

// Result returns what has been written.
func (e *Encoder) Result() string { return string(e.buf) }

func (e *Encoder) value() {
	if !e.afterKey && e.comma {
		e.buf = append(e.buf, ',')
	}
	e.afterKey, e.comma = false, true
}

// Object writes an object; members calls Key and a value for each member.
func (e *Encoder) Object(members func()) {
	e.value()
	e.buf = append(e.buf, '{')
	e.comma = false
	members()
	e.buf = append(e.buf, '}')
	e.comma = true
}

// Array writes an array; elements writes each element.
func (e *Encoder) Array(elements func()) {
	e.value()
	e.buf = append(e.buf, '[')
	e.comma = false
	elements()
	e.buf = append(e.buf, ']')
	e.comma = true
}

// Key writes a member name. The next call must write its value.
func (e *Encoder) Key(name string) *Encoder {
	if e.comma {
		e.buf = append(e.buf, ',')
	}
	e.quote(name)
	e.buf = append(e.buf, ':')
	e.afterKey = true
	return e
}

// String writes a string.
func (e *Encoder) String(s string) {
	e.value()
	e.quote(s)
}

// Int writes an integer.
func (e *Encoder) Int(n int) { e.Int64(int64(n)) }

// Int64 writes an integer.
func (e *Encoder) Int64(n int64) {
	e.value()
	e.buf = strconv.AppendInt(e.buf, n, 10)
}

// Float writes a number.
func (e *Encoder) Float(f float64) {
	e.value()
	e.buf = strconv.AppendFloat(e.buf, f, 'g', -1, 64)
}

// Bool writes a boolean.
func (e *Encoder) Bool(b bool) {
	e.value()
	e.buf = strconv.AppendBool(e.buf, b)
}

// Null writes null.
func (e *Encoder) Null() {
	e.value()
	e.buf = append(e.buf, "null"...)
}

// Value writes a type that implements Marshaler.
func (e *Encoder) Value(v Marshaler) { v.EncodeJSON(e) }

const hexDigits = "0123456789abcdef"

// Keys returns the keys of a map in order, so that the same map is always
// written the same way. The generated codecs use it.
func Keys[K ~string, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func (e *Encoder) quote(s string) {
	e.buf = append(e.buf, '"')
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x20 && c != '"' && c != '\\' {
			continue
		}
		e.buf = append(e.buf, s[start:i]...)
		start = i + 1
		switch c {
		case '"', '\\':
			e.buf = append(e.buf, '\\', c)
		case '\n':
			e.buf = append(e.buf, '\\', 'n')
		case '\r':
			e.buf = append(e.buf, '\\', 'r')
		case '\t':
			e.buf = append(e.buf, '\\', 't')
		default:
			e.buf = append(e.buf, '\\', 'u', '0', '0', hexDigits[c>>4], hexDigits[c&0xf])
		}
	}
	e.buf = append(e.buf, s[start:]...)
	e.buf = append(e.buf, '"')
}
