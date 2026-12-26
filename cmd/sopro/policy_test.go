package main

import (
	"strings"
	"testing"
)

func TestPolicyMeta(t *testing.T) {
	tag, err := policyMeta("", "")
	if err != nil || !strings.Contains(tag, `content="default-src 'self'; script-src 'self' 'wasm-unsafe-eval';`) {
		t.Fatalf("default policy = %q, %v", tag, err)
	}
	if strings.Contains(tag, "unsafe-inline") || strings.Contains(tag, "'unsafe-eval'") || strings.Contains(tag, "connect-src") {
		t.Fatalf("default policy allows too much: %q", tag)
	}
	tag, err = policyMeta("", "https://api.example.com wss://live.example.com:8443")
	if err != nil || !strings.Contains(tag, "; connect-src 'self' https://api.example.com wss://live.example.com:8443\">") {
		t.Fatalf("policy with origins = %q, %v", tag, err)
	}
	for _, bad := range []string{"api.example.com", "https://api.example.com/v1", "https://a.example; script-src *", "*"} {
		if _, err := policyMeta("", bad); err == nil {
			t.Errorf("-connect %q was accepted", bad)
		}
	}
	if tag, err = policyMeta("none", ""); err != nil || tag != "" {
		t.Fatalf("no policy = %q, %v", tag, err)
	}
	tag, err = policyMeta(`default-src 'none'; img-src "x"`, "")
	if err != nil || !strings.Contains(tag, `content="default-src 'none'; img-src &#34;x&#34;">`) {
		t.Fatalf("own policy = %q, %v", tag, err)
	}
	if _, err = policyMeta("default-src 'self'", "https://api.example.com"); err == nil {
		t.Fatal("-policy and -connect together were accepted")
	}
}
