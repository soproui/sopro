// Package num parses integers without strconv.ParseInt and strconv.Atoi.
//
// Those functions report failures as *strconv.NumError, whose message
// quotes the input, and quoting brings Unicode tables with it: about 12 KB
// of compressed WebAssembly under TinyGo, measured in M4. Formatting
// (strconv.Itoa) has no such cost and is used freely.
package num

// ParseInt reads a decimal integer: an optional "-" and one or more digits,
// nothing else. It reports false for anything else or on overflow.
func ParseInt(text string) (int64, bool) {
	neg := false
	i := 0
	if len(text) > 0 && text[0] == '-' {
		neg, i = true, 1
	}
	if i == len(text) {
		return 0, false
	}
	const limit = 1 << 63
	var n uint64
	for ; i < len(text); i++ {
		c := text[i]
		if c < '0' || c > '9' || n > limit/10 {
			return 0, false
		}
		n = n*10 + uint64(c-'0')
		if n > limit {
			return 0, false
		}
	}
	if neg {
		return -int64(n), true // limit itself wraps to the minimum, as it should
	}
	if n == limit {
		return 0, false
	}
	return int64(n), true
}

// Atoi is ParseInt for int.
func Atoi(text string) (int, bool) {
	n, ok := ParseInt(text)
	if !ok || int64(int(n)) != n {
		return 0, false
	}
	return int(n), true
}
