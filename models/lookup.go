package models

import (
	"time"

	"github.com/muimsd/laravel-postgis-go/postgis"
)

// Lookup is a place where someone asked for delivery.
type Lookup struct {
	ID        int64                            `json:"id"`
	Location  postgis.Geography[postgis.Point] `json:"location"`
	CreatedAt time.Time                        `json:"created_at"`
}
