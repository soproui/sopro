// Package cssbundle selects and compacts the CSS shipped with an
// application.
//
// A Sopro stylesheet is divided into sections by header comments:
//
//	/* ---- Table ---- */
//	/* @when sopro-table sopro-sort */
//	.sopro-table { ... }
//
// A section with an @when line is kept only when one of the listed class
// names occurs in the compiled WebAssembly binary. A section may have
// several @when lines: each one is the condition of the rules between it
// and the next. Both compilers drop the
// code of widgets the application never calls, and with it the class names
// that code would write, so the binary itself says which widgets are used.
// Sections without @when are always kept.
package cssbundle

import (
	"bytes"
	"strings"
)

// Section is one part of a stylesheet.
type Section struct {
	Name string
	When []string // class names; empty means always
	CSS  string
}

const headerPrefix = "/* ---- "

// Parse splits a stylesheet into its sections. What comes before the first
// header is a section named "base".
func Parse(css string) []Section {
	var sections []Section
	cur := Section{Name: "base"}
	var body strings.Builder
	rules := false   // the section has something besides comments
	comment := false // the line is inside a comment that began on another
	flush := func() {
		cur.CSS = body.String()
		if strings.TrimSpace(cur.CSS) != "" || len(sections) > 0 {
			sections = append(sections, cur)
		}
		body.Reset()
		rules = false
	}
	for _, line := range strings.SplitAfter(css, "\n") {
		trimmed := strings.TrimSpace(line)
		wasComment := comment
		if comment || strings.HasPrefix(trimmed, "/*") {
			comment = !strings.Contains(trimmed, "*/")
		}
		switch {
		case wasComment:
		case strings.HasPrefix(trimmed, headerPrefix):
			flush()
			name := strings.TrimPrefix(trimmed, headerPrefix)
			name, _, _ = strings.Cut(name, " ----")
			cur = Section{Name: name}
		case strings.HasPrefix(trimmed, "/* @when ") && strings.HasSuffix(trimmed, "*/"):
			// A condition after rules is for the rules that follow it: the
			// ones before keep theirs.
			if rules {
				flush()
				cur = Section{Name: cur.Name}
			}
			cur.When = strings.Fields(strings.TrimSuffix(strings.TrimPrefix(trimmed, "/* @when "), "*/"))
			continue
		case trimmed != "" && !strings.HasPrefix(trimmed, "/*"):
			rules = true
		}
		body.WriteString(line)
	}
	flush()
	return sections
}

// Select returns the sections of css that binary needs, and their names.
func Select(css string, binary []byte) (kept string, names []string) {
	var out strings.Builder
	for _, s := range Parse(css) {
		use := len(s.When) == 0
		for _, class := range s.When {
			if bytes.Contains(binary, []byte(class)) {
				use = true
				break
			}
		}
		if use {
			out.WriteString(s.CSS)
			names = append(names, s.Name)
		}
	}
	return out.String(), names
}

// Compact removes comments, indentation and blank lines. It does not
// rewrite rules, so the result is the same stylesheet.
func Compact(css string) string {
	var b strings.Builder
	b.Grow(len(css))
	var quote byte
	for i := 0; i < len(css); i++ {
		c := css[i]
		switch {
		case quote != 0:
			if c == '\\' && i+1 < len(css) {
				b.WriteByte(c)
				i++
				c = css[i]
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '/' && i+1 < len(css) && css[i+1] == '*':
			end := strings.Index(css[i+2:], "*/")
			if end < 0 {
				i = len(css)
			} else {
				i += end + 3
			}
			continue
		}
		b.WriteByte(c)
	}
	var out strings.Builder
	for _, line := range strings.Split(b.String(), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out.WriteString(line)
			out.WriteByte('\n')
		}
	}
	return out.String()
}
