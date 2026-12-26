package main

import (
	"fmt"
	"net/url"
	"strings"
)

// defaultPolicy is the Content Security Policy of a built page. Everything
// comes from the page's own origin; scripts are the two files of the build
// and may compile WebAssembly, which is what 'wasm-unsafe-eval' allows and
// all it allows: eval and inline scripts stay forbidden, and so do inline
// style attributes and <style> elements. Images may also be the previews of
// chosen files (blob:) and data: URLs.
const defaultPolicy = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; img-src 'self' blob: data:; object-src 'none'; base-uri 'none'; form-action 'self'"

// policyMeta returns the <meta> element that carries the page's policy, or
// "" when the application asks for none. connect lists the other origins
// the application may call.
func policyMeta(policy, connect string) (string, error) {
	origins := strings.Fields(connect)
	switch {
	case policy != "" && len(origins) > 0:
		return "", fmt.Errorf("-connect adds to Sopro's policy; with -policy, write the origins in the policy")
	case policy == "none":
		return "", nil
	case policy == "":
		policy = defaultPolicy
		if len(origins) > 0 {
			for _, origin := range origins {
				u, err := url.Parse(origin)
				if err != nil || u.Scheme == "" || u.Host == "" || u.Scheme+"://"+u.Host != origin {
					return "", fmt.Errorf("-connect %s: not an origin, such as https://api.example.com", origin)
				}
			}
			policy += "; connect-src 'self' " + strings.Join(origins, " ")
		}
	}
	// Quotes around keywords are left as they are, so that the page reads
	// like the policy.
	text := strings.NewReplacer("&", "&amp;", `"`, "&#34;", "<", "&lt;", ">", "&gt;").Replace(policy)
	return `<meta http-equiv="Content-Security-Policy" content="` + text + `">` + "\n", nil
}
