package ui

// latinBase maps U+00C0..U+017F (Latin-1 Supplement and Latin Extended-A)
// to the unaccented lowercase letter, or to '.' when there is none.
const latinBase = "aaaaaa.ceeeeiiii.nooooo.ouuuuy.saaaaaa.ceeeeiiii.nooooo.ouuuuy.yaaaaaaccccccccddddeeeeeeeeeegggggggghhhhiiiiiiiiii..jjkk.llllll..llnnnnnn...oooooo..rrrrrrssssssssttttttuuuuuuuuuuuuwwyyyzzzzzz."

// foldAt returns the folded form of the character of s that starts at i and
// the number of bytes it takes. Only ASCII and the two-byte letters of the
// table change; any other byte is returned as it is, one at a time, which
// compares longer characters exactly.
func foldAt(s string, i int) (c byte, size int) {
	c = s[i]
	switch {
	case c >= 'A' && c <= 'Z':
		return c + 'a' - 'A', 1
	case c >= 0xC3 && c <= 0xC5 && i+1 < len(s) && s[i+1]&0xC0 == 0x80:
		// U+00C0..U+017F are the two-byte sequences C3 80 .. C5 BF.
		if base := latinBase[int(c-0xC3)<<6|int(s[i+1]&0x3F)]; base != '.' {
			return base, 2
		}
	}
	return c, 1
}

// Fold returns s in a form that suits searching: lowercase and without
// accents, so that "São Paulo" and "sao paulo" are the same text. It covers
// the Latin letters of Western and Central European languages (up to
// U+017F) and leaves every other character as it is. The Unicode case
// tables, which would weigh on every application, are not used.
func Fold(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); {
		c, size := foldAt(s, i)
		out = append(out, c)
		i += size
	}
	return string(out)
}

// hasPrefixFold reports whether text starts with prefix, ignoring case and
// accents, without building the folded texts.
func hasPrefixFold(text, prefix string) bool {
	i, j := 0, 0
	for j < len(prefix) {
		if i >= len(text) {
			return false
		}
		a, na := foldAt(text, i)
		b, nb := foldAt(prefix, j)
		if a != b {
			return false
		}
		i, j = i+na, j+nb
	}
	return true
}

// ContainsFold reports whether text contains part, ignoring case and
// accents as Fold does.
func ContainsFold(text, part string) bool {
	for i := 0; i <= len(text); i++ {
		if hasPrefixFold(text[i:], part) {
			return true
		}
	}
	return false
}

// startsWithFold reports whether text, after leading spaces, starts with
// prefix, ignoring case and accents.
func startsWithFold(text, prefix string) bool {
	i := 0
	for i < len(text) && (text[i] == ' ' || text[i] == '\n' || text[i] == '\t') {
		i++
	}
	return hasPrefixFold(text[i:], prefix)
}
