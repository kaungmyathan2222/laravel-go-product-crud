package apitokens

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// User authenticates a request by the bearer token it carries, and is the
// guard behind every route in the protected group.
func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	user, err := model.Query[models.User]().Where("api_token", "=", digest(token)).First(r)

	return auth.Found(&user, err)
}

type NewToken struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().Where("email", "=", form.Email).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	// An unknown address and a wrong password answer alike, so the response
	// never reveals which addresses have an account...
	if db.IsNotFound(err) || !hash.Check(form.Password, user.Password) {
		return web.Abort(http.StatusUnauthorized)
	}

	token := str.Random(40)
	if err := model.Update(r, &user, db.Values{"api_token": digest(token)}); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"token": token})
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := model.Update(r, user, db.Values{"api_token": nil}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// digest is what the database stores, so a leaked users table leaks no
// working tokens. SHA-256 keeps the column searchable, which bcrypt wouldn't.
func digest(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
