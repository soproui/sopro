# Content Security Policy

A page built by `sopro build` carries a Content Security Policy, in a `<meta>` element at the top of `index.html`. It works on any host, including the ones that do not let you set headers.

```
default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; img-src 'self' blob: data:; object-src 'none'; base-uri 'none'; form-action 'self'
```

| Part | What it means |
|---|---|
| `default-src 'self'` | Scripts, styles, fonts, images, requests and frames come from the page's own origin and nowhere else. |
| `script-src 'self' 'wasm-unsafe-eval'` | The only scripts are files of the origin: the runtime and the bridge. `'wasm-unsafe-eval'` lets them compile the application, which is WebAssembly, and allows nothing else: `eval`, inline scripts and event handler attributes are refused. |
| `img-src 'self' blob: data:` | Images may also be the previews of files the user chose (`dom.File.URL()`) and `data:` URLs. |
| `object-src 'none'` | No plugins. |
| `base-uri 'none'` | Nothing can change what relative addresses mean. |
| `form-action 'self'` | A form cannot be sent to another origin. |

Styles have no part of their own, so they follow `default-src`: the stylesheet of the build is allowed, and `<style>` elements and `style` attributes written in markup are refused. Sopro needs neither. `Node.SetStyle` and everything built on it set styles from the script, which a policy does not restrict.

## An API on another origin

By default the application can only call its own origin. Name the others when building:

```sh
sopro build -connect "https://api.example.com wss://live.example.com"
```

This adds `connect-src 'self' https://api.example.com wss://live.example.com` to the policy. Each one is an origin: a scheme and a host, with a port when it has one, and no path.

## Another policy, or none

```sh
sopro build -policy "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; img-src 'self' https://images.example.com"
sopro build -policy none
```

`-policy` with a text writes that policy instead of Sopro's; use it when the application needs something the default refuses, such as images from another origin. It must keep `'wasm-unsafe-eval'` in `script-src`, or the application does not start. `sopro audit` fails a page whose policy has `'unsafe-inline'` or `'unsafe-eval'`.

`-policy none` writes no policy, for a host that sends its own in a `Content-Security-Policy` header. `sopro audit` notes that the page has none.

## What a `<meta>` cannot do

Browsers ignore `frame-ancestors`, `report-uri`, `report-to` and `sandbox` in a policy that comes in the page. To forbid other sites from showing the application in a frame, the host has to send a header:

```
Content-Security-Policy: frame-ancestors 'none'
```

A header and the `<meta>` add up: the browser applies both, and what either refuses is refused. `sopro serve` sends no such header.

## While developing

`sopro dev` serves the same page with the same policy. Its script that reloads the page is a file of its own, not an inline script, for that reason. With `-proxy`, the backend is reached through the development server, on the same origin, so no `-connect` is needed there.

## What is checked

`tests/browser` runs every example under the policy, in Chrome, Firefox and Safari, and a scenario fails when the browser reports that the policy refused anything. The scenarios of `hello` and of the reference application also try an inline script, `eval`, a `style` attribute and a request to another origin, and check that each is refused and reported.

Safari reports a refused `style` attribute each time a `<select>` is created, by any script, for a style of its own inside the control. The control looks and works the same with and without the policy (measured), and the report says nothing about the application; the tests set it aside, and a console open in Safari shows it.

Not checked: browsers older than the current ones. `'wasm-unsafe-eval'` is understood by Chrome 97, Firefox 102 and Safari 16 and later; an older browser that does not know the word refuses to compile WebAssembly under this policy, and the application does not start there.
