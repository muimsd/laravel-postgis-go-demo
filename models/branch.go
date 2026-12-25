package models

import (
	"time"

	"github.com/muimsd/laravel-postgis-go/postgis"
	"go.laravel.com/model"
)

type Branch struct {
	model.Model

	ID        int64                            `json:"id"`
	Name      string                           `json:"name"`
	Address   string                           `json:"address"`
	Location  postgis.Geography[postgis.Point] `json:"location"`
	CreatedAt time.Time                        `json:"created_at"`
	UpdatedAt time.Time                        `json:"updated_at"`

	Zones []Zone `json:"zones,omitzero" model:"has_many"`
}
