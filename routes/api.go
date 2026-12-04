package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/products"
	"app/handlers/registrations"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/register", registrations.Store).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("register"))

	route.Post("/tokens", apitokens.Store).
		Name("tokens.store").
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("tokens"))

	signedIn := route.Middleware(auth.Via(apitokens.User))

	signedIn.Delete("/tokens", apitokens.Destroy).Name("tokens.destroy")

	signedIn.Resource("products", routing.Resource{
		Index:   products.Index,
		Store:   products.Store,
		Show:    products.Show,
		Update:  products.Update,
		Destroy: products.Destroy,
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
