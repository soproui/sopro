package ptbr

import "github.com/soproui/sopro/ui"

// CPF is the mask of the taxpayer number of a person: 000.000.000-00.
func CPF() ui.Mask { return ui.NewMask("000.000.000-00") }

// CNPJ is the mask of the taxpayer number of a company, in the format in
// force since July 2026: twelve letters or digits and two check digits,
// shown as 12.ABC.345/01DE-35. A number made only of digits is a valid
// instance of it.
func CNPJ() ui.Mask { return ui.NewMask("**.***.***/****-00").Upper() }

// CPFOrCNPJ takes either document: a CPF up to eleven digits, a CNPJ
// beyond that or as soon as a letter is typed.
func CPFOrCNPJ() ui.Mask {
	return ui.NewMask("000.000.000-00", "**.***.***/****-00").Upper()
}

// CEP is the mask of the postal code: 00000-000.
func CEP() ui.Mask { return ui.NewMask("00000-000") }

// Phone is the mask of a telephone number with its area code: a landline
// as (11) 3333-4444 and a mobile as (11) 93333-4444.
func Phone() ui.Mask { return ui.NewMask("(00) 0000-0000", "(00) 00000-0000") }

// ValidCPF reports whether v, eleven digits without punctuation, is a CPF
// with correct check digits. Numbers of one repeated digit are refused.
func ValidCPF(v string) bool {
	if len(v) != 11 || repeated(v) {
		return false
	}
	for _, n := range [2]int{9, 10} {
		sum := 0
		for i := 0; i < n; i++ {
			if v[i] < '0' || v[i] > '9' {
				return false
			}
			sum += int(v[i]-'0') * (n + 1 - i)
		}
		if d := sum * 10 % 11 % 10; int(v[n]-'0') != d {
			return false
		}
	}
	return true
}

// ValidCNPJ reports whether v, fourteen characters without punctuation, is
// a CNPJ with correct check digits. Letters must be in upper case, as the
// mask leaves them.
func ValidCNPJ(v string) bool {
	if len(v) != 14 || repeated(v) {
		return false
	}
	for _, n := range [2]int{12, 13} {
		sum := 0
		for i := 0; i < n; i++ {
			ch := v[i]
			if !(ch >= '0' && ch <= '9') && !(ch >= 'A' && ch <= 'Z') {
				return false
			}
			// Weights run from 2 to 9 starting at the right.
			sum += int(ch-'0') * ((n-1-i)%8 + 2)
		}
		d := 11 - sum%11
		if d >= 10 {
			d = 0
		}
		if int(v[n])-'0' != d {
			return false
		}
	}
	return true
}

func repeated(v string) bool {
	for i := 1; i < len(v); i++ {
		if v[i] != v[0] {
			return false
		}
	}
	return true
}

// CheckCPF returns a validator for a field with the CPF mask. An empty
// field passes; combine it with ui.Required when the document is mandatory.
func CheckCPF(message string) func(string) string {
	return func(v string) string {
		if v == "" || ValidCPF(v) {
			return ""
		}
		return message
	}
}

// CheckCNPJ returns a validator for a field with the CNPJ mask.
func CheckCNPJ(message string) func(string) string {
	return func(v string) string {
		if v == "" || ValidCNPJ(v) {
			return ""
		}
		return message
	}
}

// CheckCPFOrCNPJ returns a validator for a field with the CPFOrCNPJ mask.
func CheckCPFOrCNPJ(message string) func(string) string {
	return func(v string) string {
		if v == "" || ValidCPF(v) || ValidCNPJ(v) {
			return ""
		}
		return message
	}
}
