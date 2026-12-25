// Package orders lets customers place an order and follow it.
package orders

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreOrder struct {
	ZoneID   int64                        `json:"zone_id"`
	Location postgis.Input[postgis.Point] `json:"location"`
	Name     string                       `json:"name"`
	Phone    string                       `json:"phone"`
	Address  string                       `json:"address"`
	Items    []Item                       `json:"items"`
}

type Item struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ZoneID, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Phone, rule.Required, rule.Max(30), rule.Regex(`^\+?[0-9 ()/-]{5,}$`)),
		rule.Field(&f.Address, rule.Required, rule.Max(255)),
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(20)),
	)
}

func (i *Item) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.ProductID, rule.Required),
		rule.Field(&i.Quantity, rule.Required, rule.Between(1, 50)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreOrder]()
	if err != nil {
		return web.Fail(err)
	}
	point, err := form.Location.Geometry()
	if err != nil {
		return web.Fail(err)
	}
	at := postgis.NewGeography(point)

	// The page may be old, so ask again who delivers here and for how much.
	offers, err := actions.Offers(r, at)
	if err != nil {
		return web.Fail(err)
	}
	chosen := slices.IndexFunc(offers, func(o actions.Offer) bool { return o.ZoneID == form.ZoneID })
	if chosen < 0 {
		return web.Invalid("zone_id", "This branch no longer delivers to your address. Choose another one.")
	}
	offer := offers[chosen]

	items, subtotal, err := price(r, form.Items)
	if err != nil {
		return web.Fail(err)
	}
	if len(items) < len(form.Items) {
		return web.Invalid("items", "Something in your basket is sold out. Reload the page to see what's left.")
	}
	if subtotal < offer.MinimumCents {
		return web.Invalid("items", fmt.Sprintf("%s delivers from €%.2f.", offer.BranchName, float64(offer.MinimumCents)/100))
	}

	order := models.Order{
		Token:         rand.Text(),
		BranchID:      offer.BranchID,
		ZoneID:        &offer.ZoneID,
		Status:        models.OrderPlaced,
		Name:          form.Name,
		Phone:         form.Phone,
		Address:       form.Address,
		SubtotalCents: subtotal,
		FeeCents:      offer.FeeCents,
		Location:      at,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &order); err != nil {
			return err
		}

		return model.CreateManyRelated(ctx, &order, items)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("orders.show", order.Token)
}

// price looks up the products, whose prices the browser doesn't decide.
func price(ctx context.Context, wanted []Item) (items []models.OrderItem, subtotal int, err error) {
	ids := make([]int64, len(wanted))
	for i, item := range wanted {
		ids[i] = item.ProductID
	}
	products, err := model.FindMany[models.Product](ctx, ids)
	if err != nil {
		return nil, 0, err
	}

	for _, item := range wanted {
		i := slices.IndexFunc(products, func(p models.Product) bool { return p.ID == item.ProductID })
		if i < 0 {
			continue
		}
		items = append(items, models.OrderItem{Name: products[i].Name, PriceCents: products[i].PriceCents, Quantity: item.Quantity})
		subtotal += products[i].PriceCents * item.Quantity
	}

	return items, subtotal, nil
}

// Show is the page that the customer follows the order on.
func Show(r *web.Request) *web.Response {
	order, err := model.Query[models.Order]().
		WhereEq("token", r.PathValue("token")).
		With("branch", "items").
		Sole(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Orders/Show", inertia.Props{"order": order})
}
