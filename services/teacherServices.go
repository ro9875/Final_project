package services

import (
	"database/sql"
	"errors"
	"project/database"
	"project/models"
)

func GetTeachers() ([]models.Teacher, error) {
	rows, err := database.DB.Query("SELECT id, name, phone, experience_years FROM teachers")

	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var teachers []models.Teacher

	for rows.Next() {
		var teacher models.Teacher
		if err := rows.Scan(&teacher.ID, &teacher.Name, &teacher.Phone, &teacher.Experience_years); err != nil {
			return nil, err
		}

		teachers = append(teachers, teacher)
	}

	return teachers, nil
}

func GetTeacherID(id int) (models.Teacher, error) {
	var teacher models.Teacher

	err := database.DB.QueryRow(
		"SELECT id, name, phone, experience_years FROM teachers WHERE id = $1",
		id,
	).Scan(&teacher.ID, &teacher.Name, &teacher.Phone, &teacher.Experience_years)

	if err == sql.ErrNoRows {
		return models.Teacher{}, errors.New("teacher not found")
	}

	if err != nil {
		return models.Teacher{}, err
	}

	return teacher, nil
}

func CreateTeacher(teacher models.Teacher) (models.Teacher, error) {
	err := database.DB.QueryRow(
		"INSERT INTO teachers (name, phone, experience_years) VALUES ($1, $2, $3) RETURNING id",
		teacher.Name,
		teacher.Phone,
		teacher.Experience_years,
	).Scan(&teacher.ID)

	if err != nil {
		return models.Teacher{}, err
	}

	return teacher, nil
}

func DeleteTeacher(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM teachers WHERE id = $1",
		id,
	)

	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("teacher not found")
	}

	return nil
}

func ReplaceTeacher(id int, updated models.Teacher) (models.Teacher, error) {
	result, err := database.DB.Exec(
		"UPDATE teachers SET name = $1, phone = $2, experience_years = $3 WHERE id = $4",
		updated.Name,
		updated.Phone,
		updated.Experience_years,
		id,
	)

	if err != nil {
		return models.Teacher{}, err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Teacher{}, errors.New("teacher not found")
	}

	updated.ID = id
	return updated, nil
}

func UpdateTeacher(id int, data map[string]interface{}) (models.Teacher, error) {
	var name string
	var phone string
	var experience_years int

	if v, ok := data["name"].(string); ok {
		name = v
	}
	if v, ok := data["phone"].(string); ok {
		phone = v
	}
	if v, ok := data["experience_years"].(float64); ok {
		experience_years = int(v)
	}

	var updated models.Teacher

	err := database.DB.QueryRow(
		"UPDATE teachers SET name = $1, phone = $2, experience_years = $3 WHERE id = $4 RETURNING id, name, phone, experience_years",
		name,
		phone,
		experience_years,
		id,
	).Scan(&updated.ID, &updated.Name, &updated.Phone, &updated.Experience_years)

	if err != nil {
		return models.Teacher{}, errors.New("teacher not found")
	}

	return updated, nil
}

func GetSubjectsByTeacherID(teacherID int) ([]map[string]interface{}, error) {
	rows, err := database.DB.Query(`
        SELECT 
            sub.id AS subject_id,
            sub.name AS subject_name,
            t.id AS teacher_id,
            t.name AS teacher_name
        FROM teachers t
        JOIN teacher_subjects ts ON t.id = ts.teacher_id
        JOIN subjects sub ON sub.id = ts.subject_id
        WHERE t.id = $1
        ORDER BY sub.name ASC
    `, teacherID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []map[string]interface{}
	for rows.Next() {
		var subjectID, teacherID int
		var subjectName, teacherName string
		if err := rows.Scan(&subjectID, &subjectName, &teacherID, &teacherName); err != nil {
			return nil, err
		}
		res = append(res, map[string]interface{}{
			"subject_id":   subjectID,
			"subject_name": subjectName,
			"teacher_id":   teacherID,
			"teacher_name": teacherName,
		})
	}
	return res, nil
}
