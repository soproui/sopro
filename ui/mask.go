package ui

// Mask describes the shape of a text typed by the user, such as a postal
// code or a document number, and formats it while it is typed.
//
// A pattern is made of slots and literals:
//
//	0   a digit
//	A   a letter (ASCII)
//	*   a letter or a digit
//	\   makes the next character a literal
//
// Any other character is a literal, placed by the mask: the user types only
// what fills the slots. The field of a masked Input holds the text without
// the literals ("12345678", shown as "12345-678").
//
// A mask with several patterns uses the first one that the text fits,
// so list them from the shortest to the longest:
//
//	ui.NewMask("(00) 0000-0000", "(00) 00000-0000")
type Mask struct {
	alts  []maskAlt
	upper bool
}

type maskToken struct {
	kind byte // 0 for a literal, or '0', 'A', '*'
	ch   byte // the literal
}

type maskAlt struct {
	tokens []maskToken
	slots  int
}

// NewMask returns a mask for the given patterns.
func NewMask(patterns ...string) Mask {
	m := Mask{alts: make([]maskAlt, 0, len(patterns))}
	for _, p := range patterns {
		var a maskAlt
		for i := 0; i < len(p); i++ {
			switch ch := p[i]; {
			case ch == '\\' && i+1 < len(p):
				i++
				a.tokens = append(a.tokens, maskToken{ch: p[i]})
			case ch == '0' || ch == 'A' || ch == '*':
				a.tokens = append(a.tokens, maskToken{kind: ch})
				a.slots++
			default:
				a.tokens = append(a.tokens, maskToken{ch: ch})
			}
		}
		m.alts = append(m.alts, a)
	}
	return m
}

// Upper returns the mask with letters converted to upper case as they are
// typed.
func (m Mask) Upper() Mask { m.upper = true; return m }

// Format returns raw, the text without literals, as the mask shows it.
// Characters that do not fit are left out. A literal appears once the slot
// after it is filled, and the literals at the end once every slot is.
func (m Mask) Format(raw string) string {
	if len(m.alts) == 0 {
		return raw
	}
	raw = m.Strip(raw)
	return m.pickRaw(raw).format(raw)
}

// Strip returns what text holds for the slots of the mask: the text with
// literals and everything that does not fit removed. It accepts formatted
// text, partial text and text pasted in another format.
func (m Mask) Strip(text string) string {
	if len(m.alts) == 0 {
		return text
	}
	raw, _ := m.pickText(text)
	return raw
}

// Complete reports whether raw fills every slot of one of the patterns.
func (m Mask) Complete(raw string) bool {
	raw = m.Strip(raw)
	for i := range m.alts {
		if m.alts[i].slots == len(raw) && m.alts[i].fits(raw) {
			return true
		}
	}
	return false
}

// numeric reports whether every slot of the mask takes a digit.
func (m Mask) numeric() bool {
	for _, a := range m.alts {
		for _, t := range a.tokens {
			if t.kind == 'A' || t.kind == '*' {
				return false
			}
		}
	}
	return len(m.alts) > 0
}

// MaskComplete returns a validator that accepts an empty text or one that
// fills the mask. Combine it with Required for a mandatory field.
func MaskComplete(m Mask, message string) func(string) string {
	return func(v string) string {
		if v == "" || m.Complete(v) {
			return ""
		}
		return message
	}
}

func isDigit(ch byte) bool  { return ch >= '0' && ch <= '9' }
func isLetter(ch byte) bool { return ch|0x20 >= 'a' && ch|0x20 <= 'z' }

func (t maskToken) accepts(ch byte) bool {
	switch t.kind {
	case '0':
		return isDigit(ch)
	case 'A':
		return isLetter(ch)
	case '*':
		return isDigit(ch) || isLetter(ch)
	}
	return false
}

// run returns the end of the literals that start at token i.
func (a *maskAlt) run(i int) int {
	for i < len(a.tokens) && a.tokens[i].kind == 0 {
		i++
	}
	return i
}

// strip reads text against the pattern. A run of literals is consumed only
// when the text has all of it: "+55 (51" has the literal "+55 (", while a
// lone "5" typed in an empty field is a digit. misfit reports that the
// text has a letter or digit this pattern has no place for.
func (a *maskAlt) strip(text string, upper bool) (raw string, misfit bool) {
	out := make([]byte, 0, a.slots)
	ti, pi := 0, 0
	for ti < len(text) && pi < len(a.tokens) {
		if a.tokens[pi].kind == 0 {
			end := a.run(pi)
			if n := end - pi; len(text)-ti >= n {
				same := true
				for k := 0; k < n; k++ {
					if text[ti+k] != a.tokens[pi+k].ch {
						same = false
						break
					}
				}
				if same {
					ti += n
				}
			}
			pi = end
			continue
		}
		ch := text[ti]
		ti++
		if a.tokens[pi].accepts(ch) {
			if upper && ch >= 'a' && ch <= 'z' {
				ch -= 0x20
			}
			out = append(out, ch)
			pi++
		} else if isDigit(ch) || isLetter(ch) {
			misfit = true
		}
	}
	for ; ti < len(text) && !misfit; ti++ {
		misfit = isDigit(text[ti]) || isLetter(text[ti])
	}
	return string(out), misfit
}

// fits reports whether raw, already stripped, fills the first slots.
func (a *maskAlt) fits(raw string) bool {
	if len(raw) > a.slots {
		return false
	}
	i := 0
	for _, t := range a.tokens {
		if t.kind == 0 {
			continue
		}
		if i == len(raw) {
			break
		}
		if !t.accepts(raw[i]) {
			return false
		}
		i++
	}
	return true
}

func (a *maskAlt) format(raw string) string {
	out := make([]byte, 0, len(a.tokens))
	i, mark := 0, 0
	for _, t := range a.tokens {
		if t.kind == 0 {
			out = append(out, t.ch)
			continue
		}
		if i == len(raw) {
			return string(out[:mark])
		}
		out = append(out, raw[i])
		i++
		mark = len(out)
	}
	return string(out)
}

// pickText chooses the pattern for a text as typed: the first one with a
// place for everything in it, or the last.
func (m Mask) pickText(text string) (raw string, alt *maskAlt) {
	for i := range m.alts {
		alt = &m.alts[i]
		var misfit bool
		if raw, misfit = alt.strip(text, m.upper); !misfit {
			break
		}
	}
	return raw, alt
}

// pickRaw chooses the pattern for a stripped text.
func (m Mask) pickRaw(raw string) *maskAlt {
	for i := range m.alts {
		if m.alts[i].fits(raw) {
			return &m.alts[i]
		}
	}
	return &m.alts[len(m.alts)-1]
}

// edit applies what the user did to a masked control. text is the content
// of the control after the change and caret the cursor in it; was is the
// value before, and kind the inputType of the event. It returns the new
// value, the text to show and where the cursor goes.
func (m Mask) edit(text string, caret int, was, kind string) (raw, shown string, pos int) {
	if caret < 0 || caret > len(text) {
		caret = len(text)
	}
	raw, alt := m.pickText(text)
	before, _ := alt.strip(text[:caret], m.upper)
	k := min(len(before), len(raw))
	// Deleting a literal changes nothing the mask keeps, and it would come
	// straight back: delete the character next to it instead.
	if raw == was {
		if kind == "deleteContentBackward" && k > 0 {
			raw = raw[:k-1] + raw[k:]
			k--
		} else if kind == "deleteContentForward" && k < len(raw) {
			raw = raw[:k] + raw[k+1:]
		}
	}
	alt = m.pickRaw(raw)
	shown = alt.format(raw)
	if k == len(raw) {
		return raw, shown, len(shown)
	}
	return raw, shown, len(alt.format(raw[:k]))
}
