package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

const password = "correct-horse-battery-staple"

func TestRegisteringAUser(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", map[string]any{
		"name":                  "Ada",
		"email":                 "Ada@Example.com",
		"password":              password,
		"password_confirmation": password,
	}).
		AssertCreated().
		AssertJSONPath("name", "Ada").
		AssertJSONPath("email", "ada@example.com").
		AssertJSONMissingPath("password")

	client.AssertDatabaseHas("users", db.Values{"email": "ada@example.com"})
	client.AssertDatabaseMissing("users", db.Values{"password": password})
}

func TestRegistrationValidatesInput(t *testing.T) {
	cases := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"missing name", map[string]any{"email": "a@example.com", "password": password, "password_confirmation": password}, "name"},
		{"not an email", map[string]any{"name": "Ada", "email": "nope", "password": password, "password_confirmation": password}, "email"},
		{"short password", map[string]any{"name": "Ada", "email": "a@example.com", "password": "short", "password_confirmation": "short"}, "password"},
		{"confirmation differs", map[string]any{"name": "Ada", "email": "a@example.com", "password": password, "password_confirmation": "something-else"}, "password"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := tests.New(t)

			client.PostJSON("/api/register", c.body).
				AssertUnprocessable().
				AssertInvalid(c.field)

			client.AssertDatabaseEmpty("users")
		})
	}
}

func TestRegistrationRejectsAnEmailAlreadyTaken(t *testing.T) {
	client := tests.New(t)
	register(t, client, "taken@example.com")

	client.PostJSON("/api/register", map[string]any{
		"name":                  "Impostor",
		"email":                 "taken@example.com",
		"password":              password,
		"password_confirmation": password,
	}).
		AssertUnprocessable().
		AssertInvalid("email")

	client.AssertDatabaseCount("users", 1)
}

func TestIssuingAToken(t *testing.T) {
	client := tests.New(t)
	register(t, client, "ada@example.com")

	token := client.PostJSON("/api/tokens", map[string]any{
		"email":    "ada@example.com",
		"password": password,
	}).AssertCreated().JSON[map[string]string]()["token"]

	if token == "" {
		t.Fatal("the response carried no token")
	}

	// The column holds a hash, so a leaked users table leaks no live tokens...
	client.AssertDatabaseMissing("users", db.Values{"api_token": token})

	client.WithToken(token).GetJSON("/api/products").AssertOK()
}

func TestTokensAreNotIssuedOnBadCredentials(t *testing.T) {
	cases := map[string]map[string]any{
		"wrong password": {"email": "ada@example.com", "password": "not-the-password"},
		"unknown email":  {"email": "nobody@example.com", "password": password},
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			register(t, client, "ada@example.com")

			client.PostJSON("/api/tokens", body).AssertUnauthorized()

			client.AssertDatabaseHas("users", db.Values{"api_token": nil})
		})
	}
}

func TestRevokingAToken(t *testing.T) {
	client := tests.New(t)
	authed := signedIn(t, client)

	authed.DeleteJSON("/api/tokens").AssertNoContent()

	client.AssertDatabaseHas("users", db.Values{"api_token": nil})
	authed.GetJSON("/api/products").AssertUnauthorized()
}

func TestProtectedRoutesRejectRequestsWithoutAUsableToken(t *testing.T) {
	client := tests.New(t)
	register(t, client, "ada@example.com")

	for _, c := range []*laraveltest.Client{client, client.WithToken("not-a-real-token")} {
		c.GetJSON("/api/products").AssertUnauthorized()
		c.PostJSON("/api/products", map[string]any{"name": "Sneaky", "price": "1.00"}).AssertUnauthorized()
		c.GetJSON("/api/products/1").AssertUnauthorized()
		c.PatchJSON("/api/products/1", map[string]any{"name": "Sneaky"}).AssertUnauthorized()
		c.DeleteJSON("/api/products/1").AssertUnauthorized()
		c.DeleteJSON("/api/tokens").AssertUnauthorized()
	}

	client.AssertDatabaseEmpty("products")
}

func register(t *testing.T, client *laraveltest.Client, email string) {
	t.Helper()

	client.PostJSON("/api/register", map[string]any{
		"name":                  "Ada",
		"email":                 email,
		"password":              password,
		"password_confirmation": password,
	}).AssertCreated()
}

// signedIn registers a user through the real endpoints and returns a client
// carrying their bearer token.
func signedIn(t *testing.T, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()

	email := "owner@example.com"
	register(t, client, email)

	token := client.PostJSON("/api/tokens", map[string]any{
		"email":    email,
		"password": password,
	}).AssertCreated().JSON[map[string]string]()["token"]

	if token == "" {
		t.Fatal("the response carried no token")
	}

	return client.WithToken(token)
}
