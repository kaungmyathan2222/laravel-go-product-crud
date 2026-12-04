# laravel-go-product-crud

A products CRUD JSON API built with [Laravel for Go](https://laravel.com/go),
behind bearer-token authentication — the same endpoints as the stdlib
`net/http` version in
[`product-crud`](https://github.com/kaungmyathan2222/product-crud), written the
framework's way: a resource route, a typed model, validated input structs, a
request guard, and feature tests that drive the real router.

Laravel for Go is **beta** (`go.laravel.com v0.2.0`); APIs may change before 1.0.

## Running it

Needs Go 1.27+ and Node 20+. The database is SQLite, so there's no server to start.

```bash
cp .env.example .env
laravel key:generate     # writes APP_KEY into .env
laravel migrate          # creates storage/database.sqlite
laravel dev              # app + queue worker + Vite on http://localhost:8000
```

Without the [Laravel CLI](https://laravel.com/go/docs/installation), swap
`laravel <cmd>` for `go run . <cmd>`, then `go build -o app . && ./app`.

```bash
go test ./...            # 31 feature tests, each on an isolated rolled-back database
laravel route:list
```

## Authentication

Every product route requires a token. There are no sessions and no cookies:
`routes/api.go` runs them through `auth.Via(apitokens.User)`, a
[request guard](https://laravel.com/go/docs/authentication#stateless-authentication)
that reads `Authorization: Bearer <token>` and looks the user up, answering
`401` when it can't.

| Method   | Path            | Auth  | What                                         |
| -------- | --------------- | ----- | -------------------------------------------- |
| `POST`   | `/api/register` | guest | create an account → `201` + the user         |
| `POST`   | `/api/tokens`   | guest | exchange email + password for a token        |
| `DELETE` | `/api/tokens`   | token | revoke the calling token → `204`             |

```bash
curl -X POST localhost:8000/api/register -H 'Content-Type: application/json' \
  -d '{"name":"Ada","email":"ada@example.com",
       "password":"correct-horse-battery","password_confirmation":"correct-horse-battery"}'

TOKEN=$(curl -s -X POST localhost:8000/api/tokens -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.com","password":"correct-horse-battery"}' | jq -r .token)

curl localhost:8000/api/products -H "Authorization: Bearer $TOKEN"
```

What the token is, and is not:

- **Stored as a SHA-256 hash** in `users.api_token`, never in the clear, so a
  leaked database leaks no working tokens. SHA-256 rather than bcrypt because
  the column has to be searchable; the token itself is 40 random characters, so
  it needs no slow hash.
- **Shown once**, in the response that creates it. There is no way to read it back.
- **One per user.** Issuing a token replaces the previous one, so logging in
  again signs the old client out. A real app would want a `tokens` table.
- A wrong password and an unknown address both answer a bare `401`, so the API
  never reveals which addresses have accounts.
- `/api/register` and `/api/tokens` are throttled to 10 requests per minute per
  client, in separate buckets so abuse of one doesn't lock out the other.

Passwords are bcrypt (`hash.Make`), checked with `hash.Check`. `Password`,
`RememberToken`, and `APIToken` are all `json:"-"` on the model, so none of
them can leak into a response.

## Products

Defined as one resource route, so Laravel registers all five and names them
`products.*`. `routes/api.go` paths are prefixed with `/api`. **All five
require a token.**

| Method       | Path                 | Name               | Success        |
| ------------ | -------------------- | ------------------ | -------------- |
| `GET`        | `/api/products`      | `products.index`   | `200` + array  |
| `POST`       | `/api/products`      | `products.store`   | `201` + object |
| `GET`        | `/api/products/{id}` | `products.show`    | `200` + object |
| `PUT\|PATCH` | `/api/products/{id}` | `products.update`  | `200` + object |
| `DELETE`     | `/api/products/{id}` | `products.destroy` | `204`          |

```bash
curl -X POST localhost:8000/api/products -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"Desk Lamp","description":"Warm white","price":"49.90"}'
curl -X PATCH localhost:8000/api/products/1 -H 'Content-Type: application/json' \
  -H "Authorization: Bearer $TOKEN" -d '{"price":"39.90"}'
curl -X DELETE localhost:8000/api/products/1 -H "Authorization: Bearer $TOKEN"
```

Products are a shared catalogue: any signed-in user may edit any product. There
is no `user_id` and no policy, because nothing here needs per-row ownership.

## Prices

`Price` is a `numeric.Decimal`, not a `float64`, so no cent is lost to binary
rounding. It is sent and received as a **JSON string** (`"49.90"`), which keeps
every digit for JavaScript clients. Two things to know:

- `Decimal` drops trailing zeros, so `"49.90"` comes back as `"49.9"`. Format
  for display on the client; don't expect two decimals on the wire.
- SQLite has no exact decimal type and stores the fractions as floats, so the
  tests compare prices with `Decimal.Equal`, never with `==` or strings. On
  Postgres the column is exact — switch `sqlite.Driver` to `postgres.Driver` in
  `bootstrap/app.go` and point `DATABASE_URL` at it.

## Validation

`POST /api/products` validates `StoreProduct`; `PUT`/`PATCH` validates
`EditProduct`, whose fields are `validation.Sometimes[T]` — **a field left out
keeps its current value, and `null` clears it**, so both verbs behave as a
partial update. Rules live on the input structs, never on the model, so a
request can't mass-assign `id` or the timestamps.

Failures return `422` with Laravel's error shape:

```json
{"message":"The name field is required. (and 2 more errors)",
 "errors":{"name":["The name field is required."],
           "price":["The price field must have 2 decimal places.",
                    "The price field must be at least 0."]}}
```

An unknown or unparseable id is a `404` from `model.FromRoute`, so no handler
checks for it.

## Layout

| Path | What |
| --- | --- |
| `routes/api.go` | the routes, the throttles, and the guarded group |
| `handlers/apitokens/apitokens.go` | the request guard, token issuing and revoking |
| `handlers/registrations/registrations.go` | sign-up |
| `handlers/products/products.go` | `Index`/`Store`/`Show`/`Update`/`Destroy` + the two input structs |
| `models/product.go`, `models/user.go` | the models |
| `database/migrations/` | the products table, and `api_token` on users |
| `database/factories/product.go` | the test factory |
| `tests/feature/products_test.go` | the product tests |
| `tests/feature/auth_test.go` | sign-up, token, revoke, and guest tests |

Everything else is the untouched `laravel new --go` scaffold (Inertia, React,
TypeScript, Tailwind, Vite), except `bootstrap/app.go`, where the driver is
SQLite instead of Postgres.

## What this does not have

No email verification, password reset, social login, or refresh tokens — tokens
don't expire, they're only replaced or revoked. No pagination, filtering, or
soft deletes. Listing is unpaginated and ordered by `id`. There is no frontend:
the scaffold's React welcome page is the only UI, so the API is curl-only.
