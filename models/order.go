package models

import (
	"time"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/model"
)

type OrderStatus string

const (
	OrderPlaced    OrderStatus = "placed"
	OrderOnTheWay  OrderStatus = "on_the_way"
	OrderDelivered OrderStatus = "delivered"
	OrderCancelled OrderStatus = "cancelled"
)

type Order struct {
	model.Model

	ID int64 `json:"id"`
	// Token is the secret in the link that the customer follows the order with.
	Token         string                           `json:"token"`
	BranchID      int64                            `json:"branch_id"`
	ZoneID        *int64                           `json:"zone_id"`
	Status        OrderStatus                      `json:"status"`
	Name          string                           `json:"name"`
	Phone         string                           `json:"phone"`
	Address       string                           `json:"address"`
	SubtotalCents int                              `json:"subtotal_cents"`
	FeeCents      int                              `json:"fee_cents"`
	Location      postgis.Geography[postgis.Point] `json:"location"`
	CreatedAt     time.Time                        `json:"created_at"`
	UpdatedAt     time.Time                        `json:"updated_at"`

	Branch *Branch     `json:"branch,omitzero" model:"belongs_to"`
	Items  []OrderItem `json:"items,omitzero" model:"has_many"`
}

// OrderItem keeps the name and price that a product had when it was ordered.
type OrderItem struct {
	ID         int64  `json:"id"`
	OrderID    int64  `json:"order_id"`
	Name       string `json:"name"`
	PriceCents int    `json:"price_cents"`
	Quantity   int    `json:"quantity"`
}
