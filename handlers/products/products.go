package products

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreProduct struct {
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	Price       numeric.Decimal `json:"price"`
}

func (f *StoreProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Price, rule.Required, rule.Decimal(2), rule.Min(0)),
	)
}

type EditProduct struct {
	Name        validation.Sometimes[string]          `json:"name"`
	Description validation.Sometimes[*string]         `json:"description"`
	Price       validation.Sometimes[numeric.Decimal] `json:"price"`
}

func (f *EditProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Price, rule.Required, rule.Decimal(2), rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	products, err := model.Query[models.Product]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(products)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreProduct]()
	if err != nil {
		return web.Fail(err)
	}

	product := models.Product{
		Name:        form.Name,
		Description: form.Description,
		Price:       form.Price,
	}
	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.Created(product)
}

func Show(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(product)
}

func Update(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[EditProduct]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &product, db.Values{
		"name":        form.Name,
		"description": form.Description,
		"price":       form.Price,
	}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(product)
}

func Destroy(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
