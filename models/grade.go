package models

import (
	"project/customtypes"
	"time"
)

type Grade struct {
	ID           int                      `json:"id"`
	AttendanceID int                      `json:"attendance_id"`
	GradeValue   *customtypes.NullFloat64 `json:"grade_value"`
	CreatedAt    time.Time                `json:"created_at"`
}
