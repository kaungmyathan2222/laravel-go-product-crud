package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/products"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Resource("products", routing.Resource{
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
