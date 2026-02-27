package models

type Attendance struct {
	ID         int    `json:"id"`
	StudentID  int    `json:"student_id"`
	ScheduleID int    `json:"schedule_id"`
	Date       string `json:"date"`
	WasPresent bool   `json:"was_present"`
}
