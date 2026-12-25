# ADR 0004 — Routing, asynchronous data, JSON and forms in M3

**Date:** 24/12/2026
**Status:** accepted (M3 approved on 24/12/2026)

## Context

M3 had to make Sopro able to build a real CRUD screen: routes that survive a reload, requests to a JSON API with loading, error and cancellation, forms with validation and accessible messages, a table with server-side paging and feedback to the user. The specification asks that none of this cost the developer goroutines or reflection-heavy code, and that the result stay inside the 300 KB budget for a CRUD application.

## Decisions

### 1. JSON has its own reflection-free codec

`encoding/json` was measured before deciding. A minimal TinyGo application that decodes one small struct:

| Variant | Raw | Brotli |
|---|---:|---:|
| Without JSON | 50,653 | 15,476 |
| With `encoding/json` | 1,022,889 | 274,130 |

The standard package alone would spend 86% of the CRUD budget. Package `json` therefore has explicit codecs: a type implements `DecodeJSON(*json.Decoder)` and `EncodeJSON(*json.Encoder)`, written by hand.

- The decoder is a pull parser: `d.Object(func(key string) { ... })`, `d.Array`, `d.String`, `d.Int`, `d.Float`, `d.Bool`, `d.Null`. Keys that are not read are skipped.
- The first error stops the decoder; later reads return zero values and `Err` reports it, so codecs have no error handling of their own.
- The grammar is strict (numbers, escapes, surrogate pairs, trailing data) and nesting is limited to 64 levels. A fuzz test checks that everything `encoding/json` rejects is rejected.
- `json.Slice` and `json.SliceOf` decode arrays generically.

Generating these codecs from struct tags is a natural job for a `sopro generate` command, left for a later milestone.

### 2. Asynchronous APIs take a callback and return a cancel function

Every operation that waits has the shape `start(args, done func(result, error)) (cancel func())`. After `cancel`, `done` is never called. This is the contract of `dom.Fetch`, `client.Get`, `client.Send`, `Client.Do` and of the function given to `Form.Submit`.

It needs no goroutine, works the same in both compilers and makes cancellation the default path rather than an addition: whoever starts a request holds the function that stops it.

### 3. `client.Resource` turns a load into signals

`NewResource(scope, load, deps...)` runs `load` at once, again when a dependency changes and on `Reload`. It exposes `State()` (`Loading`, `Ready`, `Failed`), `Data()` and `Err()`.

- Starting a load cancels the one in flight.
- An answer to a superseded load is discarded even if the transport delivers it, so results cannot land out of order.
- `Data` keeps the last good value while loading or after a failure: the screen dims instead of emptying.
- Disposing the scope cancels the request. Leaving a page therefore aborts what the page asked for.

### 4. Errors are typed

`*client.StatusError` (status outside 2xx, with the body), `*client.NetworkError` (the request did not complete) and `*client.DecodeError` (2xx with unexpected JSON). A `StatusError` whose body is `{"message": "...", "fields": {"email": "..."}}` exposes those through `Message` and `FieldErrors()`.

### 5. Paging has a small contract

A list endpoint answers `{"items": [...], "total": n, "page": p, "page_size": s}`, decoded by `client.Page[T]`. The request side is `client.Query` (`page`, `page_size`, `q`, `sort`, `order`), a comparable struct with `Encode` and `ParseQuery`, so it can live in a signal, drive a `Resource` and be mirrored in the URL. An API with another shape writes its own two small types; nothing else depends on this one.

### 6. The router is a signal over the History API

`router.New(routes...)` holds the current `Location` in a signal. `Route("/customers/:id", render)`, `Redirect` and `NotFound` are tried in order. `Outlet()` is a `core.Switch` keyed by the matched pattern and its parameter values, so a change of query alone does not remount the page. `Link` leaves modified clicks to the browser. `Guard` functions can redirect any navigation, including the first one and the back button; a redirect loop is cut after ten steps.

Guards decide what the interface shows. They are not access control, and the documentation says so.

`admin.NavMenu.Current(router.Path())` now marks the item of the current page with `aria-current="page"` and the item of the enclosing section (for example `/customers` while at `/customers/3`) with `aria-current="true"`.

URL escaping is done by a small internal package instead of `net/url`.

### 7. Form state lives outside the tree

`ui.NewForm()` and `ui.NewField(form, name, initial, validators...)` create state; `ui.Input(field)`, `TextArea`, `Select`, `RadioGroup`, `Checkbox` and `Switch` render it. A validator is `func(T) string` returning a message or `""`.

- A field shows its message after the user leaves it or tries to submit, not while typing the first time.
- `Form.Submit(send)` validates, focuses the first invalid control, ignores a second submission while one is in flight, and gives `send` a `done(err)`.
- An error with `FieldErrors() map[string]string` puts each message on the field of that name; the rest goes to the form's alert. `ui` finds this by interface, so it does not import `client`.
- Editing a field clears its server message.

Every control is rendered with its label (`<label for>` or a wrapping `<label>`, `<legend>` for a radio group), `aria-describedby` pointing at the help and error texts, `aria-invalid`, and an error element with `aria-live="polite"`. The form has `novalidate`: messages are ours, so they are consistent and translatable.

### 8. The table shows what it is given

`ui.Table(rows, key, columns...)` renders a page of rows with keyed reconciliation. Sorting is a signal the headers write (`aria-sort` follows it); paging is `ui.Pagination`; filtering is whatever produces `rows`. The server does the work. `Busy` dims the rows and sets `aria-busy`; `Empty` is shown only when a load has finished with nothing.

### 9. Toasts and confirmation

`ui.NewToaster()` is created by the application and mounted once; `Show` can be called from anywhere. Success and info messages use `role="status"`, danger and warning use `role="alert"`. `ui.ConfirmDialog` is the M2 `Dialog` with two buttons; focus starts on the cancel button.

### 10. Asset URLs are absolute

`sopro build` now writes `/assets/...` in `index.html` (`-base` changes the prefix). With relative URLs a reload at `/customers/3` would look for `/customers/assets/...`.

## Differences from the specification's examples

- The specification sketches `fetch` returning a value; here it takes a callback (decision 2). A blocking form can be layered on top for the standard compiler later, but it would not be the portable one.
- Struct tags are not read. Codecs are explicit until a generator exists (decision 1).

## Alternatives considered

- **`encoding/json`.** Rejected by the measurement above.
- **Goroutines and channels for requests.** They work in both compilers but make cancellation and ordering the caller's problem, and they pull the scheduler into every screen.
- **Decoding in JavaScript (`JSON.parse`) and walking the object through `syscall/js`.** Smaller code, but one boundary crossing per field; rejected for lists. Worth measuring again if decoding ever shows up in a profile.
- **Field errors by struct tag.** Requires reflection.
- **Hash routing.** No server configuration needed, but worse URLs and no path for a future server-rendered shell. `sopro serve` and the example server show the one rule the History API needs: unknown paths answer with `index.html`.

## Consequences

- The CRUD example transfers 123 KB with Brotli, 41% of its budget.
- Each type exchanged with the server needs two hand-written methods until a generator exists.
- The router assumes the application is served from the root path. `-base` moves the assets, not the routes.
- A `Resource` holds one value. Caches shared between pages, optimistic updates and retries with backoff are not provided.
- `ui.css` is still selected per package: an application that imports `ui` ships the form and table styles whether it uses them or not (about 1 KB with Brotli).
