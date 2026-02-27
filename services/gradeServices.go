package services

import (
	"database/sql"
	"errors"
	"project/database"
	"project/models"
)

func GetGrades() ([]models.Grade, error) {
	rows, err := database.DB.Query(
		"SELECT id, attendance_id, grade_value, created_at FROM grades",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var grades []models.Grade

	for rows.Next() {
		var grade models.Grade
		if err := rows.Scan(
			&grade.ID,
			&grade.AttendanceID,
			&grade.GradeValue,
			&grade.CreatedAt,
		); err != nil {
			return nil, err
		}
		grades = append(grades, grade)
	}

	return grades, nil
}

func GetGradeID(id int) (models.Grade, error) {
	var grade models.Grade

	err := database.DB.QueryRow(
		"SELECT id, attendance_id, grade_value, created_at FROM grades WHERE id = $1",
		id,
	).Scan(
		&grade.ID,
		&grade.AttendanceID,
		&grade.GradeValue,
		&grade.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return models.Grade{}, errors.New("grade not found")
	}
	if err != nil {
		return models.Grade{}, err
	}

	return grade, nil
}

func CreateGrade(grade models.Grade) (models.Grade, error) {
	err := database.DB.QueryRow(
		`INSERT INTO grades (attendance_id, grade_value, created_at)
         VALUES ($1, $2, $3)
         RETURNING id, created_at`,
		grade.AttendanceID,
		grade.GradeValue,
		grade.CreatedAt,
	).Scan(&grade.ID, &grade.CreatedAt)

	if err != nil {
		return models.Grade{}, err
	}

	return grade, nil
}

func DeleteGrade(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM grades WHERE id = $1",
		id,
	)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("grade not found")
	}

	return nil
}

func ReplaceGrade(id int, updated models.Grade) (models.Grade, error) {
	result, err := database.DB.Exec(
		"UPDATE grades SET attendance_id = $1, grade_value = $2 WHERE id = $3",
		updated.AttendanceID,
		updated.GradeValue,
		id,
	)
	if err != nil {
		return models.Grade{}, err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Grade{}, errors.New("grade not found")
	}

	updated.ID = id

	return updated, nil
}

func UpdateGrade(id int, data map[string]interface{}) (models.Grade, error) {
	var attendanceID int
	var gradeValue int64

	if v, ok := data["attendance_id"].(float64); ok {
		attendanceID = int(v)
	}
	if v, ok := data["grade_value"].(float64); ok {
		gradeValue = int64(v)
	}

	var updated models.Grade

	err := database.DB.QueryRow(
		`UPDATE grades 
		 SET attendance_id = $1, grade_value = $2
		 WHERE id = $3
		 RETURNING id, attendance_id, grade_value, created_at`,
		attendanceID,
		gradeValue,
		id,
	).Scan(
		&updated.ID,
		&updated.AttendanceID,
		&updated.GradeValue,
		&updated.CreatedAt,
	)

	if err != nil {
		return models.Grade{}, errors.New("grade not found")
	}

	return updated, nil
}
