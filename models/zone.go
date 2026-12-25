package models

import (
	"time"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/model"
)

// Zone is an area that a branch delivers to, for a fee.
type Zone struct {
	model.Model

	ID           int64                              `json:"id"`
	BranchID     int64                              `json:"branch_id"`
	Name         string                             `json:"name"`
	FeeCents     int                                `json:"fee_cents"`
	MinimumCents int                                `json:"minimum_cents"`
	Area         postgis.Geography[postgis.Polygon] `json:"area"`
	CreatedAt    time.Time                          `json:"created_at"`
	UpdatedAt    time.Time                          `json:"updated_at"`

	Branch *Branch `json:"branch,omitzero" model:"belongs_to"`
}
