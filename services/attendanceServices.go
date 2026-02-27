package services

import (
	"database/sql"
	"errors"
	"project/database"
	"project/models"
)

func GetAttendances() ([]models.Attendance, error) {
	rows, err := database.DB.Query(
		"SELECT id, student_id, schedule_id, date, was_present FROM attendance",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attendances []models.Attendance

	for rows.Next() {
		var att models.Attendance
		if err := rows.Scan(
			&att.ID,
			&att.StudentID,
			&att.ScheduleID,
			&att.Date,
			&att.WasPresent,
		); err != nil {
			return nil, err
		}
		attendances = append(attendances, att)
	}

	return attendances, nil
}

func GetAttendanceID(id int) (models.Attendance, error) {
	var att models.Attendance

	err := database.DB.QueryRow(
		"SELECT id, student_id, schedule_id, date, was_present FROM attendance WHERE id = $1",
		id,
	).Scan(
		&att.ID,
		&att.StudentID,
		&att.ScheduleID,
		&att.Date,
		&att.WasPresent,
	)

	if err == sql.ErrNoRows {
		return models.Attendance{}, errors.New("attendance not found")
	}
	if err != nil {
		return models.Attendance{}, err
	}

	return att, nil
}

func GetAttendanceByStudentID(studentID int) ([]models.Attendance, error) {
	rows, err := database.DB.Query(
		"SELECT id, student_id, schedule_id, date, was_present FROM attendance WHERE student_id = $1",
		studentID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attendances []models.Attendance

	for rows.Next() {
		var att models.Attendance
		if err := rows.Scan(
			&att.ID,
			&att.StudentID,
			&att.ScheduleID,
			&att.Date,
			&att.WasPresent,
		); err != nil {
			return nil, err
		}
		attendances = append(attendances, att)
	}

	return attendances, nil
}

func CreateAttendance(att models.Attendance) (models.Attendance, error) {
	err := database.DB.QueryRow(
		`INSERT INTO attendance (student_id, schedule_id, date, was_present)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		att.StudentID,
		att.ScheduleID,
		att.Date,
		att.WasPresent,
	).Scan(&att.ID)

	if err != nil {
		return models.Attendance{}, err
	}

	return att, nil
}

func DeleteAttendance(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM attendance WHERE id = $1",
		id,
	)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("attendance not found")
	}

	return nil
}

func ReplaceAttendance(id int, updated models.Attendance) (models.Attendance, error) {
	result, err := database.DB.Exec(
		`UPDATE attendance 
		 SET student_id = $1, schedule_id = $2, date = $3, was_present = $4
		 WHERE id = $5`,
		updated.StudentID,
		updated.ScheduleID,
		updated.Date,
		updated.WasPresent,
		id,
	)
	if err != nil {
		return models.Attendance{}, err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Attendance{}, errors.New("attendance not found")
	}

	updated.ID = id
	return updated, nil
}

func UpdateAttendance(id int, data map[string]interface{}) (models.Attendance, error) {
	var studentID int
	var scheduleID int
	var date string
	var wasPresent bool

	if v, ok := data["student_id"].(float64); ok {
		studentID = int(v)
	}
	if v, ok := data["schedule_id"].(float64); ok {
		scheduleID = int(v)
	}
	if v, ok := data["date"].(string); ok {
		date = v
	}
	if v, ok := data["was_present"].(bool); ok {
		wasPresent = v
	}

	var updated models.Attendance

	err := database.DB.QueryRow(
		`UPDATE attendance 
		 SET student_id = $1, schedule_id = $2, date = $3, was_present = $4
		 WHERE id = $5
		 RETURNING id, student_id, schedule_id, date, was_present`,
		studentID,
		scheduleID,
		date,
		wasPresent,
		id,
	).Scan(
		&updated.ID,
		&updated.StudentID,
		&updated.ScheduleID,
		&updated.Date,
		&updated.WasPresent,
	)

	if err != nil {
		return models.Attendance{}, errors.New("attendance not found")
	}

	return updated, nil
}
