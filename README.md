# laravel-go-product-crud

A products CRUD JSON API built with [Laravel for Go](https://laravel.com/go) —
the same endpoints as the stdlib `net/http` version in
[`product-crud`](https://github.com/kaungmyathan2222/product-crud), written the
framework's way: a resource route, a typed model, validated input structs, and
feature tests that drive the real router.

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
go test ./...            # 18 feature tests, each on an isolated rolled-back database
laravel route:list
```

## Endpoints

Defined as one resource route in `routes/api.go`, so Laravel registers all five
and names them `products.*`. `routes/api.go` paths are prefixed with `/api`.

| Method       | Path                 | Name               | Success        |
| ------------ | -------------------- | ------------------ | -------------- |
| `GET`        | `/api/products`      | `products.index`   | `200` + array  |
| `POST`       | `/api/products`      | `products.store`   | `201` + object |
| `GET`        | `/api/products/{id}` | `products.show`    | `200` + object |
| `PUT\|PATCH` | `/api/products/{id}` | `products.update`  | `200` + object |
| `DELETE`     | `/api/products/{id}` | `products.destroy` | `204`          |

```bash
curl -X POST localhost:8000/api/products -H 'Content-Type: application/json' \
  -d '{"name":"Desk Lamp","description":"Warm white","price":"49.90"}'
curl localhost:8000/api/products
curl -X PATCH localhost:8000/api/products/1 -H 'Content-Type: application/json' -d '{"price":"39.90"}'
curl -X DELETE localhost:8000/api/products/1
```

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

`POST` validates `StoreProduct`; `PUT`/`PATCH` validates `EditProduct`, whose
fields are `validation.Sometimes[T]` — **a field left out keeps its current
value, and `null` clears it**, so both verbs behave as a partial update. Rules
live on the input structs, never on the model, so a request can't mass-assign
`id` or the timestamps.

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
| `routes/api.go` | the resource route |
| `handlers/products/products.go` | `Index`/`Store`/`Show`/`Update`/`Destroy` + the two input structs |
| `models/product.go` | the model |
| `database/migrations/*_create_products_table.go` | the table |
| `database/factories/product.go` | the test factory |
| `tests/feature/products_test.go` | the feature tests |

Everything else is the untouched `laravel new --go` scaffold (Inertia, React,
TypeScript, Tailwind, Vite), except `bootstrap/app.go`, where the driver is
SQLite instead of Postgres.

## What this does not have

No auth, pagination, filtering, or soft deletes — nothing here needed them.
Listing is unpaginated and ordered by `id`.
