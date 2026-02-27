package services

import (
	"database/sql"
	"errors"
	"project/database"
	"project/models"
)

func GetClasses() ([]models.Class, error) {
	rows, err := database.DB.Query(
		"SELECT id, name FROM classes",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var classes []models.Class

	for rows.Next() {
		var class models.Class
		if err := rows.Scan(
			&class.ID,
			&class.Name,
		); err != nil {
			return nil, err
		}
		classes = append(classes, class)
	}

	return classes, nil
}

func GetClassID(id int) (models.Class, error) {
	var class models.Class

	err := database.DB.QueryRow(
		"SELECT id, name FROM classes WHERE id = $1",
		id,
	).Scan(&class.ID, &class.Name)

	if err == sql.ErrNoRows {
		return models.Class{}, errors.New("class not found")
	}
	if err != nil {
		return models.Class{}, err
	}

	return class, nil
}

func CreateClass(class models.Class) (models.Class, error) {
	err := database.DB.QueryRow(
		"INSERT INTO classes (name) VALUES ($1) RETURNING id",
		class.Name,
	).Scan(&class.ID)

	if err != nil {
		return models.Class{}, err
	}

	return class, nil
}

func DeleteClass(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM classes WHERE id = $1",
		id,
	)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("class not found")
	}

	return nil
}

func ReplaceClass(id int, updated models.Class) (models.Class, error) {
	result, err := database.DB.Exec(
		"UPDATE classes SET name = $1 WHERE id = $2",
		updated.Name,
		id,
	)
	if err != nil {
		return models.Class{}, err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Class{}, errors.New("class not found")
	}

	updated.ID = id
	return updated, nil
}

func UpdateClass(id int, data map[string]interface{}) (models.Class, error) {
	var name string

	if v, ok := data["name"].(string); ok {
		name = v
	}

	var updated models.Class

	err := database.DB.QueryRow(
		`UPDATE classes 
		 SET name = $1
		 WHERE id = $2
		 RETURNING id, name`,
		name,
		id,
	).Scan(&updated.ID, &updated.Name)

	if err != nil {
		return models.Class{}, errors.New("class not found")
	}

	return updated, nil
}

func GetStudentsByClassID(classID int) (map[string]interface{}, error) {

	var className string
	err := database.DB.QueryRow(`SELECT name FROM classes WHERE id = $1`, classID).Scan(&className)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("class not found")
		}
		return nil, err
	}

	rows, err := database.DB.Query(`SELECT name FROM students WHERE class_id = $1 ORDER BY name`, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		students = append(students, name)
	}

	result := map[string]interface{}{
		"class_name": className,
		"students":   students,
	}
	return result, nil
}
