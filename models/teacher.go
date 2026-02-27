package models

import (
	"project/customtypes"
)

type Teacher struct {
	ID               int                     `json:"id"`
	Name             string                  `json:"name"`
	Phone            *customtypes.NullString `json:"phone"`
	Experience_years int                     `json:"experience_years"`
}
