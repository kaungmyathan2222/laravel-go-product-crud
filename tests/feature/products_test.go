package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestListingProducts(t *testing.T) {
	client := signedIn(t, tests.New(t))
	products := client.CreateMany(3, factories.Product)

	client.GetJSON("/api/products").
		AssertOK().
		AssertJSONCount("", 3).
		AssertJSONPath("0.name", products[0].Name).
		AssertJSONPath("2.name", products[2].Name)
}

func TestListingProductsWhenThereAreNone(t *testing.T) {
	client := signedIn(t, tests.New(t))

	client.GetJSON("/api/products").AssertOK().AssertJSONCount("", 0)
}

func TestCreatingAProduct(t *testing.T) {
	client := signedIn(t, tests.New(t))

	client.PostJSON("/api/products", map[string]any{
		"name":        "Mechanical Keyboard",
		"description": "A 65% board.",
		"price":       "129.99",
	}).
		AssertCreated().
		AssertJSONPath("name", "Mechanical Keyboard").
		AssertJSONPathWhere("price", worth("129.99")).
		AssertJSONPathWhere("id", func(id int64) bool { return id > 0 })

	client.AssertDatabaseHas("products", db.Values{
		"name":        "Mechanical Keyboard",
		"description": "A 65% board.",
	})
}

func TestCreatingAProductWithoutADescription(t *testing.T) {
	client := signedIn(t, tests.New(t))

	client.PostJSON("/api/products", map[string]any{"name": "Mousepad", "price": "0.00"}).
		AssertCreated().
		AssertJSONPath("description", nil)

	client.AssertDatabaseCount("products", 1)
}

func TestCreatingAProductValidatesInput(t *testing.T) {
	cases := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"missing name", map[string]any{"price": "1.00"}, "name"},
		{"blank name", map[string]any{"name": "", "price": "1.00"}, "name"},
		{"missing price", map[string]any{"name": "Cable"}, "price"},
		{"negative price", map[string]any{"name": "Cable", "price": "-1.00"}, "price"},
		{"too many decimals", map[string]any{"name": "Cable", "price": "1.005"}, "price"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			client := signedIn(t, tests.New(t))

			client.PostJSON("/api/products", c.body).
				AssertUnprocessable().
				AssertInvalid(c.field)

			client.AssertDatabaseEmpty("products")
		})
	}
}

func TestShowingAProduct(t *testing.T) {
	client := signedIn(t, tests.New(t))
	product := client.Create(factories.Product)

	client.GetJSON(client.Route("products.show", "product", product.ID)).
		AssertOK().
		AssertJSONPath("name", product.Name).
		AssertJSONPathWhere("price", worth(product.Price.String()))
}

func TestUpdatingOneFieldLeavesTheRestAlone(t *testing.T) {
	client := signedIn(t, tests.New(t))
	product := client.Create(factories.Product)

	client.PatchJSON(path(product.ID), map[string]any{"price": "7.50"}).
		AssertOK().
		AssertJSONPath("name", product.Name).
		AssertJSONPathWhere("price", worth("7.50"))

	stored := refresh(t, client, product.ID)
	if stored.Name != product.Name {
		t.Errorf("name = %q, want it unchanged at %q", stored.Name, product.Name)
	}
	if !stored.Price.Equal(numeric.MustParse("7.50")) {
		t.Errorf("price = %s, want 7.50", stored.Price)
	}
}

func TestUpdatingEveryField(t *testing.T) {
	client := signedIn(t, tests.New(t))
	product := client.Create(factories.Product)

	client.PutJSON(path(product.ID), map[string]any{
		"name":        "Renamed",
		"description": nil,
		"price":       "3.00",
	}).
		AssertOK().
		AssertJSONPath("name", "Renamed").
		AssertJSONPath("description", nil)

	stored := refresh(t, client, product.ID)
	if stored.Description != nil {
		t.Errorf("description = %q, want it cleared", *stored.Description)
	}
	if !stored.Price.Equal(numeric.MustParse("3.00")) {
		t.Errorf("price = %s, want 3.00", stored.Price)
	}
}

func TestUpdatingAProductValidatesInput(t *testing.T) {
	client := signedIn(t, tests.New(t))
	product := client.Create(factories.Product)

	client.PatchJSON(path(product.ID), map[string]any{"price": "-5.00"}).
		AssertUnprocessable().
		AssertInvalid("price")

	if stored := refresh(t, client, product.ID); !stored.Price.Equal(product.Price) {
		t.Errorf("price = %s, want it unchanged at %s", stored.Price, product.Price)
	}
}

func TestDeletingAProduct(t *testing.T) {
	client := signedIn(t, tests.New(t))
	product := client.Create(factories.Product)

	client.DeleteJSON(path(product.ID)).AssertNoContent()

	client.AssertDatabaseEmpty("products")
}

func TestMissingProductsAreNotFound(t *testing.T) {
	client := signedIn(t, tests.New(t))

	client.GetJSON("/api/products/999999").AssertNotFound()
	client.GetJSON("/api/products/not-a-number").AssertNotFound()
	client.PatchJSON("/api/products/999999", map[string]any{"name": "Nope"}).AssertNotFound()
	client.DeleteJSON("/api/products/999999").AssertNotFound()
}

// worth compares decimals by value, because SQLite stores a decimal column's
// fractions as floats, so "7.50" reads back as "7.5"...
func worth(want string) func(numeric.Decimal) bool {
	expected := numeric.MustParse(want)

	return func(got numeric.Decimal) bool { return got.Equal(expected) }
}

func refresh(t *testing.T, client *laraveltest.Client, id int64) models.Product {
	t.Helper()

	product, err := model.Find[models.Product](client.Context(), id)
	if err != nil {
		t.Fatalf("reading product %d: %v", id, err)
	}

	return product
}

func path(id int64) string {
	return "/api/products/" + strconv.FormatInt(id, 10)
}
