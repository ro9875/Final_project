package services

import (
	"database/sql"
	"errors"
	"project/database"
	"project/models"
)

func GetSchedules() ([]models.Schedule, error) {
	rows, err := database.DB.Query(
		`SELECT id, class_id, subject_id, teacher_id, day_of_week, lesson_number, room 
		 FROM schedule`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []models.Schedule

	for rows.Next() {
		var schedule models.Schedule
		if err := rows.Scan(
			&schedule.ID,
			&schedule.ClassID,
			&schedule.SubjectID,
			&schedule.TeacherID,
			&schedule.DayOfWeek,
			&schedule.LessonNumber,
			&schedule.Room,
		); err != nil {
			return nil, err
		}

		schedules = append(schedules, schedule)
	}

	return schedules, nil
}

func GetScheduleID(id int) (models.Schedule, error) {
	var schedule models.Schedule

	err := database.DB.QueryRow(
		`SELECT id, class_id, subject_id, teacher_id, day_of_week, lesson_number, room
		 FROM schedule WHERE id = $1`,
		id,
	).Scan(
		&schedule.ID,
		&schedule.ClassID,
		&schedule.SubjectID,
		&schedule.TeacherID,
		&schedule.DayOfWeek,
		&schedule.LessonNumber,
		&schedule.Room,
	)

	if err == sql.ErrNoRows {
		return models.Schedule{}, errors.New("schedule not found")
	}

	if err != nil {
		return models.Schedule{}, err
	}

	return schedule, nil
}

func CreateSchedule(schedule models.Schedule) (models.Schedule, error) {
	err := database.DB.QueryRow(
		`INSERT INTO schedule 
		(class_id, subject_id, teacher_id, day_of_week, lesson_number, room)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`,
		schedule.ClassID,
		schedule.SubjectID,
		schedule.TeacherID,
		schedule.DayOfWeek,
		schedule.LessonNumber,
		schedule.Room,
	).Scan(&schedule.ID)

	if err != nil {
		return models.Schedule{}, err
	}

	return schedule, nil
}

func DeleteSchedule(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM schedule WHERE id = $1",
		id,
	)

	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("schedule not found")
	}

	return nil
}

func ReplaceSchedule(id int, updated models.Schedule) (models.Schedule, error) {
	result, err := database.DB.Exec(
		`UPDATE schedule 
		 SET class_id = $1,
		     subject_id = $2,
		     teacher_id = $3,
		     day_of_week = $4,
		     lesson_number = $5,
		     room = $6
		 WHERE id = $7`,
		updated.ClassID,
		updated.SubjectID,
		updated.TeacherID,
		updated.DayOfWeek,
		updated.LessonNumber,
		updated.Room,
		id,
	)

	if err != nil {
		return models.Schedule{}, err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Schedule{}, errors.New("schedule not found")
	}

	updated.ID = id
	return updated, nil
}

func UpdateSchedule(id int, data map[string]interface{}) (models.Schedule, error) {
	var classID, subjectID, teacherID, dayOfWeek, lessonNumber int
	var room string

	if v, ok := data["class_id"].(float64); ok {
		classID = int(v)
	}
	if v, ok := data["subject_id"].(float64); ok {
		subjectID = int(v)
	}
	if v, ok := data["teacher_id"].(float64); ok {
		teacherID = int(v)
	}
	if v, ok := data["day_of_week"].(float64); ok {
		dayOfWeek = int(v)
	}
	if v, ok := data["lesson_number"].(float64); ok {
		lessonNumber = int(v)
	}
	if v, ok := data["room"].(string); ok {
		room = v
	}

	var updated models.Schedule

	err := database.DB.QueryRow(
		`UPDATE schedule 
		 SET class_id = $1,
		     subject_id = $2,
		     teacher_id = $3,
		     day_of_week = $4,
		     lesson_number = $5,
		     room = $6
		 WHERE id = $7
		 RETURNING id, class_id, subject_id, teacher_id, day_of_week, lesson_number, room`,
		classID,
		subjectID,
		teacherID,
		dayOfWeek,
		lessonNumber,
		room,
		id,
	).Scan(
		&updated.ID,
		&updated.ClassID,
		&updated.SubjectID,
		&updated.TeacherID,
		&updated.DayOfWeek,
		&updated.LessonNumber,
		&updated.Room,
	)

	if err != nil {
		return models.Schedule{}, errors.New("schedule not found")
	}

	return updated, nil
}
