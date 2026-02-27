package models

import (
	"project/customtypes"
)

type Student struct {
	ID            int                     `json:"id"`
	Name          string                  `json:"name"`
	Parent_number *customtypes.NullString `json:"parent_number"`
	ClassID       int                     `json:"class_id"`
	Birthday      string                  `json:"birthday"`
}
