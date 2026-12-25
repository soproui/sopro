package ui

import "testing"

func TestMaskFormatAndStrip(t *testing.T) {
	cep := NewMask("00000-000")
	for _, c := range []struct{ got, want string }{
		{cep.Format(""), ""},
		{cep.Format("12345"), "12345"},
		{cep.Format("123456"), "12345-6"},
		{cep.Format("12345678999"), "12345-678"},
		{cep.Format("12a34"), "1234"},
		{cep.Strip("12345-678"), "12345678"},
		{cep.Strip(" 12.345-678 "), "12345678"},
		{NewMask("AAA-0*00").Upper().Format("abc1d23"), "ABC-1D23"},
		{NewMask("00%").Format("12"), "12%"},
		{NewMask("00%").Format("1"), "1"},
		{NewMask(`\0\A-00`).Format("12"), "0A-12"},
		{NewMask(`\0\A-00`).Strip("0A-12"), "12"},
		// A literal that is also a digit: read as a literal only when all
		// of the run is there.
		{NewMask("+55 (00) 0000").Format("5112"), "+55 (51) 12"},
		{NewMask("+55 (00) 0000").Strip("+55 (51) 12"), "5112"},
		{NewMask("+55 (00) 0000").Strip("5"), "5"},
		{Mask{}.Format("abc"), "abc"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
	if !cep.Complete("12345678") || cep.Complete("1234567") || cep.Complete("") {
		t.Error("Complete")
	}
	if MaskComplete(cep, "x")("") != "" || MaskComplete(cep, "x")("123") != "x" || MaskComplete(cep, "x")("12345678") != "" {
		t.Error("MaskComplete")
	}
	if !cep.numeric() || NewMask("A0").numeric() {
		t.Error("numeric")
	}
}

func TestMaskEdit(t *testing.T) {
	cpf := NewMask("000.000.000-00")
	for _, c := range []struct {
		name, text string
		caret      int
		was, kind  string
		raw, shown string
		pos        int
	}{
		{"typing", "1234", 4, "123", "insertText", "1234", "123.4", 5},
		{"typing in the middle", "1293.456", 3, "123456", "insertText", "1293456", "129.345.6", 3},
		{"typing before a literal", "1239.456", 4, "123456", "insertText", "1239456", "123.945.6", 5},
		{"backspace over a digit", "123.", 4, "1234", "deleteContentBackward", "123", "123", 3},
		{"backspace over a literal", "123456", 3, "123456", "deleteContentBackward", "12456", "124.56", 2},
		{"delete over a literal", "123456", 3, "123456", "deleteContentForward", "12356", "123.56", 3},
		{"paste", "529.982.247-25", 14, "", "insertFromPaste", "52998224725", "529.982.247-25", 14},
		{"paste with noise", "cpf: 529 982 247 25!", 20, "", "insertFromPaste", "52998224725", "529.982.247-25", 14},
		{"no caret", "12345", -1, "", "", "12345", "123.45", 6},
	} {
		raw, shown, pos := cpf.edit(c.text, c.caret, c.was, c.kind)
		if raw != c.raw || shown != c.shown || pos != c.pos {
			t.Errorf("%s: got %q %q %d, want %q %q %d", c.name, raw, shown, pos, c.raw, c.shown, c.pos)
		}
	}
	// The pattern changes with the length and the cursor follows.
	phone := NewMask("(00) 0000-0000", "(00) 00000-0000")
	raw, shown, pos := phone.edit("(11) 3333-44445", 15, "1133334444", "insertText")
	if raw != "11333344445" || shown != "(11) 33334-4445" || pos != 15 {
		t.Errorf("phone: %q %q %d", raw, shown, pos)
	}
	raw, shown, pos = phone.edit("(11) 3334-4445", 8, "11333344445", "deleteContentBackward")
	if raw != "1133344445" || shown != "(11) 3334-4445" || pos != 8 {
		t.Errorf("phone shrinking: %q %q %d", raw, shown, pos)
	}
}
