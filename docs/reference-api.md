# The reference API

This is the HTTP contract between the reference application (`examples/reference`) and its backend. The implementation in `examples/api` is a Go program that keeps everything in memory; it exists to exercise the application and to run in tests. Any backend that honors this contract can take its place, and the document is written so that one can be built from it alone.

Run both together:

```sh
go run ./cmd/sopro build -o dist/reference ./examples/reference
go run ./examples/api/serve -secured -dist dist/reference
```

The demo account is `ana@example.com` with the password `sopro-demo`.

## Conventions

- Everything lives under `/api`, on the same origin as the application. No CORS is involved.
- Bodies are JSON in both directions. Successful responses carry `Cache-Control: no-store`.
- **Money** is an integer number of cents (`total_cents`). It is never a floating-point number, on either side.
- **Dates** are `YYYY-MM-DD` strings.
- **Errors** have a status outside 2xx and the body below. `fields` is present for validation errors (422) and maps a field name to its message; the application shows each message next to the control of that name.

  ```json
  {"message": "Some fields are invalid", "fields": {"email": "This e-mail is already in use"}}
  ```

- **Lists** are paged by the server and share one shape and one set of query parameters:

  ```json
  {"items": [], "total": 57, "page": 2, "page_size": 10}
  ```

  | Parameter | Meaning |
  |---|---|
  | `page` | 1-based; a page past the end answers with the last page, and says so in `page` |
  | `page_size` | 1 to 100, default 10 |
  | `q` | free-text search |
  | `sort`, `order` | field name, and `desc` for descending |

| Status | When |
|---|---|
| 400 | The body is not valid JSON |
| 401 | No session, or the session ended |
| 403 | A state-changing request without the `X-Requested-With` header |
| 404 | No such endpoint or record |
| 405 | The endpoint exists but not for this method |
| 409 | The request conflicts with the current state of the record |
| 422 | Validation failed; see `fields` |

## Session and security

The session is a cookie named `sopro_session`: `HttpOnly`, `SameSite=Strict`, `Path=/api`, and `Secure` when served over TLS. The application never sees the token, so it has nothing to store; it learns who is signed in by asking.

| Request | Answer |
|---|---|
| `POST /api/session` with `{"email", "password"}` | 200 and the profile, setting the cookie; 401 with the same message whichever of the two is wrong; 422 when one is empty |
| `GET /api/session` | 200 and the profile, or 401 |
| `DELETE /api/session` | 204, ending the session and clearing the cookie |

Every other endpoint answers 401 without a session. In addition, every request that is not a `GET` must carry an `X-Requested-With` header (any value) or it is refused with 403: a page of another site can make the browser send a request with the cookie, but cannot add a custom header to it. `SameSite=Strict` already stops those requests in current browsers; the header is a second, independent check.

What a production backend must add, and this example does not have: password hashing, a limit on sign-in attempts, session expiry and rotation, TLS, and authorization per record. The interface hiding a menu item or redirecting to the login page is a convenience; the API must authorize every request by itself.

## Profile

```json
{"name": "Ana Lima", "email": "ana@example.com", "role": "Administrator",
 "phone": "+55 81 5550-0100", "bio": "", "notify_email": true}
```

| Request | Answer |
|---|---|
| `GET /api/profile` | 200 and the profile |
| `PUT /api/profile` | 200 and the saved profile; 422 with `fields` |

`role` is read-only: it is ignored in a `PUT`. Validation: `name` of at least 3 characters; a valid `email` that no customer uses; `phone` with digits, spaces, `+`, `-` and parentheses only; `bio` of at most 280 characters.

## Notifications

```json
{"items": [{"id": 1, "title": "…", "body": "…", "date": "2027-10-11", "read": false}], "unread": 3}
```

| Request | Answer |
|---|---|
| `GET /api/notifications` | 200 and the list |
| `POST /api/notifications/{id}/read` | 200 and the whole list after the change; 404 |
| `POST /api/notifications/read-all` | 200 and the whole list after the change |

The actions answer with the list so that the application replaces what it shows without a second request. Nothing is pushed and the application does not poll: the count is loaded after sign-in and when the page of notifications opens.

## Customers

```json
{"id": 1, "name": "Ana Lima", "email": "ana.lima1@example.com", "plan": "free",
 "channel": "email", "notes": "", "active": true, "newsletter": false}
```

| Request | Answer |
|---|---|
| `GET /api/customers` | 200 and a page. `q` searches name and e-mail; `sort` is `name`, `email` or `plan`; filters: `plan=free\|pro\|enterprise`, `active=true\|false` |
| `POST /api/customers` | 201 and the customer; 422 |
| `GET /api/customers/{id}` | 200; 404 |
| `PUT /api/customers/{id}` | 200 and the customer; 422; 404 |
| `DELETE /api/customers/{id}` | 204, removing the customer's orders too; 404 |
| `GET /api/customers/{id}/orders` | 200 and a page of orders, as in the list of orders |

Validation: `name` of at least 3 characters; a valid `email` not used by another customer; `plan` one of the three; `channel` either `email` or `phone`.

## Orders

```json
{"id": 140, "number": "SO-1140", "customer_id": 28, "customer": "Elisa Melo",
 "date": "2027-10-09", "status": "open", "items": 4, "total_cents": 197100}
```

| Request | Answer |
|---|---|
| `GET /api/orders` | 200 and a page, newest first by default. `q` searches the number and the customer's name; `sort` is `date`, `total` or `customer`; filters: `status=open\|paid\|shipped\|canceled`, `customer` (an id), `from` and `to` (dates as `YYYY-MM-DD`, both inclusive) |
| `GET /api/orders/{id}` | 200 and the order with its `lines`: `[{"description", "quantity", "unit_cents"}]`; 404 |
| `POST /api/orders/{id}/status` with `{"status"}` | 200 and the order with its lines; 409 when the change is not allowed from the current status |

An order goes `open` → `paid` → `shipped`, or `open` → `canceled`. Anything else answers 409 with a message that names the current status. The application treats 409 as "someone changed this first": it shows the message and loads the order again.

## Dashboard and report

`GET /api/dashboard`:

```json
{"customers": 57, "active_customers": 43, "orders": 140, "open_orders": 12,
 "revenue_cents": 12502700, "recent_orders": []}
```

`revenue_cents` is the sum of the orders that are paid or shipped; `recent_orders` holds the five newest orders.

`GET /api/reports/sales?group=month|status|plan` (default `month`; another value answers 422):

```json
{"group": "status", "rows": [{"label": "open", "orders": 12, "total_cents": 1502300}],
 "total": {"label": "Total", "orders": 140, "total_cents": 12502700}}
```

Rows are sorted by label. Canceled orders are counted in `orders` and add nothing to `total_cents`. The rows always add up to `total`.

## Test controls

The example backend also answers under `/api/_test/`, without a session, so that the browser tests can provoke slow, failing and out-of-order responses, and end sessions. They are documented in `examples/api/api.go`. They are part of the example, not of the contract: a real backend has nothing like them.
