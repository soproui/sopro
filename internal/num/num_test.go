package num

import (
	"strconv"
	"testing"
)

func TestParseIntAgreesWithStrconv(t *testing.T) {
	for _, in := range []string{
		"0", "-0", "7", "-7", "0012", "9223372036854775807", "9223372036854775808", "-9223372036854775808",
		"-9223372036854775809", "18446744073709551616", "99999999999999999999999", "", "-", "+1", "1.0", " 1",
		"1 ", "1e3", "0x10", "١", "--1",
	} {
		want, err := strconv.ParseInt(in, 10, 64)
		got, ok := ParseInt(in)
		if in == "+1" { // strconv accepts a plus sign; JSON and Sopro's URLs do not
			err = strconv.ErrSyntax
		}
		if ok != (err == nil) || (ok && got != want) {
			t.Errorf("ParseInt(%q) = %d, %v; strconv gives %d, %v", in, got, ok, want, err)
		}
	}
	if n, ok := Atoi("-42"); n != -42 || !ok {
		t.Errorf("Atoi = %d, %v", n, ok)
	}
}

func FuzzParseInt(f *testing.F) {
	f.Add("123")
	f.Add("-9223372036854775808")
	f.Fuzz(func(t *testing.T, in string) {
		want, err := strconv.ParseInt(in, 10, 64)
		if len(in) > 0 && in[0] == '+' {
			err = strconv.ErrSyntax
		}
		got, ok := ParseInt(in)
		if ok != (err == nil) || (ok && got != want) {
			t.Fatalf("ParseInt(%q) = %d, %v; strconv gives %d, %v", in, got, ok, want, err)
		}
	})
}
