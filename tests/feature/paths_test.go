package feature_test

import (
	"fmt"

	"app/models"
)

func zonePath(z *models.Zone) string      { return fmt.Sprintf("/zones/%d", z.ID) }
func deliveryPath(o *models.Order) string { return fmt.Sprintf("/deliveries/%d", o.ID) }
