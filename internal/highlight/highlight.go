// Package highlight splits source code into tokens by kind, for a block of
// code shown with colors. It is what the tutor uses, and is small on
// purpose: it tells a keyword from a string from a comment, and does not
// parse. Whatever it is given, the tokens put together are the source,
// byte for byte, so what is shown is what is copied.
package highlight

import "strings"

// Kind is what a token is, as far as its color goes.
type Kind uint8

const (
	Plain   Kind = iota // names, spaces and anything not told apart
	Keyword             // a word of the language
	String              // a quoted text
	Comment             // a comment
	Number              // a number, with its unit in CSS
	Type                // a type; a key in JSON; a property in CSS; an attribute in HTML; an option in a shell
	Func                // a function being called or declared; the command of a shell line; a tag in HTML
	Punct               // operators and brackets
)

// Token is a piece of the source and its kind.
type Token struct {
	Kind Kind
	Text string
}

// The languages Tokens knows. Any other name is shown as plain text.
const (
	Go    = "go"
	JSON  = "json"
	HTML  = "html"
	CSS   = "css"
	Shell = "shell"
	SQL   = "sql"
	JS    = "js"
	Text  = "text"
)

// language says how the words of a language are told apart.
type language struct {
	keywords  string // between spaces
	types     string // between spaces
	line      string // what starts a comment that ends with the line
	block     bool   // /* comments */
	quotes    string // the characters that open and close a string
	foldCase  bool   // keywords in any case
	calls     bool   // a name before "(" is a function
	wordExtra string // characters that are part of a name, besides letters, digits and "_"
}

var languages = map[string]*language{
	Go: {
		keywords: " break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var nil true false iota ",
		types:    " any bool byte comparable complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr ",
		line:     "//", block: true, quotes: "\"`'", calls: true,
	},
	JS: {
		keywords: " async await break case catch class const continue default delete do else export extends finally for from function if import in instanceof let new of return static super switch this throw try typeof var void while yield null undefined true false ",
		line:     "//", block: true, quotes: "\"`'", calls: true, wordExtra: "$",
	},
	SQL: {
		keywords: " select from where and or not null is in like between as join left right inner outer on group by order having limit offset insert into values update set delete create table index unique primary key foreign references default drop alter add column begin commit rollback transaction distinct union all exists case when then else end asc desc if ",
		types:    " integer int bigint smallint text varchar char boolean bool real float double numeric decimal date time timestamp blob ",
		line:     "--", block: true, quotes: "'\"", foldCase: true, calls: true,
	},
	JSON: {keywords: " true false null ", quotes: "\""},
	CSS:  {block: true, quotes: "\"'", wordExtra: "-"},
}

// Tokens splits src, written in lang, into tokens. The texts of the tokens,
// in order, are src.
func Tokens(lang, src string) []Token {
	switch lang {
	case HTML:
		return markup(src)
	case Shell:
		return shell(src)
	}
	l := languages[lang]
	if l == nil {
		return []Token{{Plain, src}}
	}
	return l.tokens(src, lang)
}

// Detect guesses the language of a piece of code from how it starts and
// what it holds. A guess is for code that does not say what it is: Go, when
// nothing says otherwise.
func Detect(src string) string {
	s := strings.TrimSpace(src)
	first, _, _ := strings.Cut(s, "\n")
	word, _, _ := strings.Cut(strings.TrimPrefix(first, "$ "), " ")
	switch word {
	case "sopro", "go", "tinygo", "cd", "git", "brotli", "curl", "mkdir", "export", "./scripts/check-budgets.sh", "./scripts/install-toolchain.sh":
		return Shell
	}
	switch {
	case s == "":
		return Text
	case strings.HasSuffix(first, "/") && !strings.Contains(first, " "):
		return Text // a directory and what is in it
	case strings.HasPrefix(s, "<"):
		return HTML
	case (s[0] == '{' || s[0] == '[') && strings.Contains(s, "\":"):
		return JSON
	case strings.Contains(s, ":=") || strings.Contains(s, "func ") || strings.Contains(s, "package ") || strings.Contains(s, "ui."):
		return Go
	case strings.HasPrefix(s, "@"), strings.Contains(first, "{") && !strings.ContainsAny(first, "(=") && !goStarts(first):
		return CSS // a selector and its block
	}
	return Go
}

// goStarts reports whether a line starts with a word of Go that is followed
// by a block.
func goStarts(line string) bool {
	word, _, _ := strings.Cut(line, " ")
	switch word {
	case "type", "func", "if", "for", "switch", "select", "go", "var", "const", "import", "defer", "return", "}":
		return true
	}
	return false
}

func isLetter(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || c >= 0x80
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

// builder collects tokens, joining neighbors of the same kind.
type builder struct{ out []Token }

func (b *builder) add(kind Kind, text string) {
	if text == "" {
		return
	}
	if n := len(b.out); n > 0 && b.out[n-1].Kind == kind {
		b.out[n-1].Text += text
		return
	}
	b.out = append(b.out, Token{kind, text})
}

// quoted returns the end of the string that starts at i with the quote
// src[i]: after its closing quote, or the end of the line for a string that
// is not closed (a backquote may span lines), or the end of the source.
func quoted(src string, i int) int {
	q := src[i]
	for j := i + 1; j < len(src); j++ {
		switch {
		case src[j] == '\\' && q != '`':
			j++
		case src[j] == q:
			return j + 1
		case src[j] == '\n' && q != '`':
			return j
		}
	}
	return len(src)
}

// number returns the end of the number that starts at i, with what is
// written against it: an exponent, a suffix, a unit.
func number(src string, i int) int {
	j := i
	for j < len(src) && (isDigit(src[j]) || isLetter(src[j]) || src[j] == '.' || src[j] == '%') {
		if src[j] == '.' && (j+1 >= len(src) || !isDigit(src[j+1])) {
			break
		}
		j++
	}
	return j
}

func (l *language) word(c byte) bool {
	return isLetter(c) || isDigit(c) || strings.IndexByte(l.wordExtra, c) >= 0 && c != 0
}

func (l *language) tokens(src, lang string) []Token {
	var b builder
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case isSpace(c):
			j := i
			for j < len(src) && isSpace(src[j]) {
				j++
			}
			b.add(Plain, src[i:j])
			i = j
		case l.line != "" && strings.HasPrefix(src[i:], l.line):
			j := strings.IndexByte(src[i:], '\n')
			if j < 0 {
				j = len(src) - i
			}
			b.add(Comment, src[i:i+j])
			i += j
		case l.block && strings.HasPrefix(src[i:], "/*"):
			j := strings.Index(src[i+2:], "*/")
			if j < 0 {
				j = len(src) - i
			} else {
				j += 4
			}
			b.add(Comment, src[i:i+j])
			i += j
		case strings.IndexByte(l.quotes, c) >= 0:
			j := quoted(src, i)
			kind := String
			if lang == JSON {
				// A string before a colon is the name of a field.
				k := j
				for k < len(src) && isSpace(src[k]) {
					k++
				}
				if k < len(src) && src[k] == ':' {
					kind = Type
				}
			}
			b.add(kind, src[i:j])
			i = j
		case isDigit(c) || c == '.' && i+1 < len(src) && isDigit(src[i+1]) ||
			lang == CSS && c == '-' && i+1 < len(src) && isDigit(src[i+1]) ||
			lang == CSS && c == '#' && i+1 < len(src) && isHex(src[i+1]) && !selector(src, i):
			j := number(src, i+1)
			b.add(Number, src[i:j])
			i = j
		case l.word(c) || lang == CSS && c == '@':
			j := i + 1
			for j < len(src) && l.word(src[j]) {
				j++
			}
			b.add(l.kind(src, i, j, lang), src[i:j])
			i = j
		default:
			b.add(Punct, src[i:i+1])
			i++
		}
	}
	return b.out
}

// selector reports whether what is at i, in CSS, is part of a selector or
// of the condition of a rule, and not of a declaration: whether a "{" comes
// before the next ";" or "}".
func selector(src string, i int) bool {
	j := strings.IndexAny(src[i:], "{;}")
	return j >= 0 && src[i+j] == '{'
}

func isHex(c byte) bool {
	return isDigit(c) || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// kind says what the word src[i:j] is.
func (l *language) kind(src string, i, j int, lang string) Kind {
	word := src[i:j]
	if lang == CSS {
		switch {
		case word[0] == '@':
			return Keyword
		case selector(src, i):
			return Func
		case j < len(src) && src[j] == ':':
			return Type // a property, or a custom property
		}
		return Plain
	}
	key := word
	if l.foldCase {
		key = strings.ToLower(word)
	}
	switch {
	case strings.Contains(l.keywords, " "+key+" "):
		return Keyword
	case l.types != "" && strings.Contains(l.types, " "+key+" "):
		return Type
	case l.calls && j < len(src) && src[j] == '(':
		return Func
	}
	return Plain
}

// markup splits HTML: comments, tags, the names of attributes and their
// values. What is between tags is plain.
func markup(src string) []Token {
	var b builder
	for i := 0; i < len(src); {
		switch {
		case strings.HasPrefix(src[i:], "<!--"):
			j := strings.Index(src[i:], "-->")
			if j < 0 {
				j = len(src) - i
			} else {
				j += 3
			}
			b.add(Comment, src[i:i+j])
			i += j
		case src[i] == '<':
			j := i + 1
			if j < len(src) && (src[j] == '/' || src[j] == '!') {
				j++
			}
			b.add(Punct, src[i:j])
			i = j
			for j < len(src) && (isLetter(src[j]) || isDigit(src[j]) || src[j] == '-') {
				j++
			}
			b.add(Func, src[i:j])
			i = j
			// Inside the tag, up to its ">".
			for i < len(src) && src[i] != '>' {
				c := src[i]
				switch {
				case c == '"' || c == '\'':
					j = quoted(src, i)
					b.add(String, src[i:j])
					i = j
				case isLetter(c):
					j = i
					for j < len(src) && (isLetter(src[j]) || isDigit(src[j]) || src[j] == '-' || src[j] == ':') {
						j++
					}
					b.add(Type, src[i:j])
					i = j
				case isSpace(c):
					b.add(Plain, src[i:i+1])
					i++
				default:
					b.add(Punct, src[i:i+1])
					i++
				}
			}
			if i < len(src) {
				b.add(Punct, ">")
				i++
			}
		default:
			j := strings.IndexByte(src[i:], '<')
			if j < 0 {
				j = len(src) - i
			}
			b.add(Plain, src[i:i+j])
			i += j
		}
	}
	return b.out
}

// shell splits the lines of a terminal: the command, its options, quoted
// texts, variables and comments.
func shell(src string) []Token {
	var b builder
	start := true // at the first word of a command
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '\n':
			b.add(Plain, "\n")
			start = true
			i++
		case isSpace(c):
			b.add(Plain, src[i:i+1])
			i++
		case c == '#' && (i == 0 || isSpace(src[i-1])):
			j := strings.IndexByte(src[i:], '\n')
			if j < 0 {
				j = len(src) - i
			}
			b.add(Comment, src[i:i+j])
			i += j
		case c == '"' || c == '\'':
			j := quoted(src, i)
			b.add(String, src[i:j])
			i = j
			start = false
		case c == '|' || c == ';' || c == '&' || c == '>' || c == '<' || c == '(' || c == ')':
			b.add(Punct, src[i:i+1])
			i++
			start = c == '|' || c == ';' || c == '&'
		default:
			j := i
			for j < len(src) && !isSpace(src[j]) && strings.IndexByte("|;&<>()\"'", src[j]) < 0 {
				j++
			}
			word := src[i:j]
			switch {
			case start && word == "$":
				b.add(Punct, word) // a prompt
			case start && strings.Contains(word, "=") && !strings.HasPrefix(word, "-"):
				b.add(Plain, word) // NAME=value before the command
			case start:
				b.add(Func, word)
				start = false
			case word[0] == '-':
				b.add(Type, word)
			case word[0] == '$':
				b.add(Number, word)
			default:
				b.add(Plain, word)
			}
			i = j
		}
	}
	return b.out
}
