package chart

import "strconv"

// span is the range of values a chart shows, and the distance between two
// of the lines drawn across it.
type span struct{ lo, hi, step float64 }

// lines is how many spaces the lines across a chart leave between them.
const lines = 4

// nice returns the first of a few round numbers (1, 1.5, 2, 2.5, 3, 4, 5 and
// 10) times a power of ten that is not less than v, which must be
// positive.
func nice(v float64) float64 {
	p := 1.0
	for p*10 <= v {
		p *= 10
	}
	for p > v {
		p /= 10
	}
	for _, m := range [...]float64{1, 1.5, 2, 2.5, 3, 4, 5, 10} {
		if m*p >= v*(1-1e-9) {
			return m * p
		}
	}
	return 10 * p
}

// floor is the whole number not greater than v.
func floor(v float64) float64 {
	n := float64(int64(v))
	if n > v {
		n--
	}
	return n
}

// fit returns a span with round numbers on its lines that holds every
// value. It starts at zero unless a value is negative, so that the height
// of a line or of a bar is its size.
func fit(sets [][]float64) span {
	lo, hi, any := 0.0, 0.0, false
	for _, set := range sets {
		for _, v := range set {
			if v != v { // not a number: left out
				continue
			}
			if !any || v > hi {
				hi = v
			}
			if !any || v < lo {
				lo = v
			}
			any = true
		}
	}
	if lo > 0 {
		lo = 0
	}
	if hi < 0 {
		hi = 0
	}
	if hi == lo {
		hi = lo + 1
	}
	step := nice((hi - lo) / lines)
	for {
		start := floor(lo/step+1e-9) * step
		if start+lines*step >= hi*(1-1e-9) {
			return span{start, start + lines*step, step}
		}
		step = nice(step * 1.0001)
	}
}

// decimals is how many digits after the point tell the lines of s apart.
func (s span) decimals() int {
	for d, scale := 0, 1.0; d < 3; d, scale = d+1, scale*10 {
		v := s.step * scale
		if r := v - floor(v+1e-9); r < 1e-6 && r > -1e-6 {
			return d
		}
	}
	return 3
}

// fixed writes v with a number of digits after the point, without the
// machinery that writing any float takes.
func fixed(v float64, decimals int) string {
	neg := v < 0
	if neg {
		v = -v
	}
	scale := int64(1)
	for i := 0; i < decimals; i++ {
		scale *= 10
	}
	n := int64(v*float64(scale) + 0.5)
	out := strconv.FormatInt(n/scale, 10)
	if decimals > 0 {
		frac := strconv.FormatInt(n%scale, 10)
		for len(frac) < decimals {
			frac = "0" + frac
		}
		out += "." + frac
	}
	if neg && n != 0 {
		out = "-" + out
	}
	return out
}

// plain writes v with up to two digits after the point and no zeros at the
// end: 37, 37.5, 0.25.
func plain(v float64) string {
	out := fixed(v, 2)
	for out[len(out)-1] == '0' {
		out = out[:len(out)-1]
	}
	if out[len(out)-1] == '.' {
		out = out[:len(out)-1]
	}
	return out
}
