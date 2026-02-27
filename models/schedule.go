package models

type Schedule struct {
	ID           int    `json:"id"`
	ClassID      int    `json:"class_id"`
	SubjectID    int    `json:"subject_id"`
	TeacherID    int    `json:"teacher_id"`
	DayOfWeek    int    `json:"day_of_week"`
	LessonNumber int    `json:"lesson_number"`
	Room         string `json:"room"`
}
