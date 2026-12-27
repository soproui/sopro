// Package urlenc percent-encodes URL components without net/url, which is
// large under TinyGo. The public entry points are in package router.
package urlenc

import "strings"

// Unescape decodes a query component: %XX sequences and "+" as a space.
// Malformed sequences are kept as they are.
func Unescape(s string) string { return unescape(s, true) }

// UnescapePath decodes a path segment: %XX sequences only, since a "+" in
// a path is a plus sign.
func UnescapePath(s string) string { return unescape(s, false) }

func unescape(s string, plus bool) string {
	if !strings.ContainsAny(s, "%+") {
		return s
	}
	buf := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '+' && plus:
			c = ' '
		case c == '%' && i+2 < len(s) && unhex(s[i+1]) >= 0 && unhex(s[i+2]) >= 0:
			c = byte(unhex(s[i+1])<<4 | unhex(s[i+2]))
			i += 2
		}
		buf = append(buf, c)
	}
	return string(buf)
}

// Escape encodes s for use as a query component or path segment.
func Escape(s string) string {
	const hex = "0123456789ABCDEF"
	var buf []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			if buf != nil {
				buf = append(buf, c)
			}
			continue
		}
		if buf == nil {
			buf = append(make([]byte, 0, len(s)+8), s[:i]...)
		}
		buf = append(buf, '%', hex[c>>4], hex[c&0xf])
	}
	if buf == nil {
		return s
	}
	return string(buf)
}

// Value returns the first value of name in a raw query string.
func Value(query, name string) string {
	for query != "" {
		var pair string
		pair, query, _ = strings.Cut(query, "&")
		k, v, _ := strings.Cut(pair, "=")
		if Unescape(k) == name {
			return Unescape(v)
		}
	}
	return ""
}

func unhex(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}
