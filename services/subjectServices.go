package services

import (
	"database/sql"
	"errors"
	"project/database"
	"project/models"
)

func GetSubjects() ([]models.Subject, error) {
	rows, err := database.DB.Query("SELECT id, name FROM subjects")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subjects []models.Subject

	for rows.Next() {
		var subject models.Subject
		if err := rows.Scan(&subject.ID, &subject.Name); err != nil {
			return nil, err
		}
		subjects = append(subjects, subject)
	}

	return subjects, nil
}

func GetSubjectID(id int) (models.Subject, error) {
	var subject models.Subject

	err := database.DB.QueryRow(
		"SELECT id, name FROM subjects WHERE id = $1",
		id,
	).Scan(&subject.ID, &subject.Name)

	if err == sql.ErrNoRows {
		return models.Subject{}, errors.New("subject not found")
	}

	if err != nil {
		return models.Subject{}, err
	}

	return subject, nil
}

func CreateSubject(subject models.Subject) (models.Subject, error) {
	err := database.DB.QueryRow(
		"INSERT INTO subjects (name) VALUES ($1) RETURNING id",
		subject.Name,
	).Scan(&subject.ID)

	if err != nil {
		return models.Subject{}, err
	}

	return subject, nil
}

func DeleteSubject(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM subjects WHERE id = $1",
		id,
	)

	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("subject not found")
	}

	return nil
}

func ReplaceSubject(id int, updated models.Subject) (models.Subject, error) {
	result, err := database.DB.Exec(
		"UPDATE subjects SET name = $1 WHERE id = $2",
		updated.Name,
		id,
	)

	if err != nil {
		return models.Subject{}, err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Subject{}, errors.New("subject not found")
	}

	updated.ID = id
	return updated, nil
}

func UpdateSubject(id int, data map[string]interface{}) (models.Subject, error) {
	var name string

	if v, ok := data["name"].(string); ok {
		name = v
	}

	var updated models.Subject

	err := database.DB.QueryRow(
		"UPDATE subjects SET name = $1 WHERE id = $2 RETURNING id, name",
		name,
		id,
	).Scan(&updated.ID, &updated.Name)

	if err != nil {
		return models.Subject{}, errors.New("subject not found")
	}

	return updated, nil
}

func GetTeachersBySubjectID(subjectID int) ([]map[string]interface{}, error) {
	rows, err := database.DB.Query(`
        SELECT 
            t.id AS teacher_id,
            t.name AS teacher_name,
            t.phone,
            t.experience_years,
            sub.id AS subject_id,
            sub.name AS subject_name
        FROM subjects sub
        JOIN teacher_subjects ts ON sub.id = ts.subject_id
        JOIN teachers t ON t.id = ts.teacher_id
        WHERE sub.id = $1
        ORDER BY t.name ASC
    `, subjectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []map[string]interface{}
	for rows.Next() {
		var teacherID, subjID int
		var teacherName, subjectName string
		var phone sql.NullString
		var experienceYears int

		if err := rows.Scan(&teacherID, &teacherName, &phone, &experienceYears, &subjID, &subjectName); err != nil {
			return nil, err
		}

		teacher := map[string]interface{}{
			"teacher_id":       teacherID,
			"teacher_name":     teacherName,
			"experience_years": experienceYears,
			"subject_id":       subjID,
			"subject_name":     subjectName,
		}
		if phone.Valid {
			teacher["phone"] = phone.String
		} else {
			teacher["phone"] = nil
		}

		res = append(res, teacher)
	}
	return res, nil
}
