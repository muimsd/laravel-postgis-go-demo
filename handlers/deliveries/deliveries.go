// Package deliveries is the staff's side of orders.
package deliveries

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	page, err := model.Query[models.Order]().With("branch", "items").Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Deliveries/Index", inertia.Props{"orders": page})
}

type UpdateDelivery struct {
	Status models.OrderStatus `json:"status"`
}

func (f *UpdateDelivery) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required,
		rule.In(models.OrderPlaced, models.OrderOnTheWay, models.OrderDelivered, models.OrderCancelled)))
}

func Update(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateDelivery]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &order, db.Values{"status": form.Status}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
