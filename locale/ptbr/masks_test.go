package ptbr

import "testing"

func TestDocuments(t *testing.T) {
	for v, want := range map[string]bool{
		"52998224725": true, "52998224724": false, "11111111111": false, "5299822472": false, "5299822472a": false,
	} {
		if ValidCPF(v) != want {
			t.Errorf("ValidCPF(%q) = %v", v, !want)
		}
	}
	for v, want := range map[string]bool{
		"11222333000181": true, "11222333000182": false, "00000000000000": false,
		"12ABC34501DE35": true, "12ABC34501DE36": false, "12abc34501de35": false, "1122233300018": false,
	} {
		if ValidCNPJ(v) != want {
			t.Errorf("ValidCNPJ(%q) = %v", v, !want)
		}
	}
	if CheckCPFOrCNPJ("x")("") != "" || CheckCPFOrCNPJ("x")("52998224725") != "" ||
		CheckCPFOrCNPJ("x")("12ABC34501DE35") != "" || CheckCPFOrCNPJ("x")("123") != "x" {
		t.Error("CheckCPFOrCNPJ")
	}
}

func TestMasks(t *testing.T) {
	for _, c := range []struct{ got, want string }{
		{CPF().Format("52998224725"), "529.982.247-25"},
		{CNPJ().Format("12abc34501de35"), "12.ABC.345/01DE-35"},
		{CEP().Format("01310100"), "01310-100"},
		{Phone().Format("1133334444"), "(11) 3333-4444"},
		{Phone().Format("11933334444"), "(11) 93333-4444"},
		{Phone().Strip("(11) 93333-4444"), "11933334444"},
		{CPFOrCNPJ().Format("52998224725"), "529.982.247-25"},
		{CPFOrCNPJ().Format("11222333000181"), "11.222.333/0001-81"},
		{CPFOrCNPJ().Format("12a"), "12.A"},
		// One more digit typed at the end of a complete CPF.
		{CPFOrCNPJ().Strip("529.982.247-251"), "529982247251"},
		{CPFOrCNPJ().Format("529982247251"), "52.998.224/7251"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}
