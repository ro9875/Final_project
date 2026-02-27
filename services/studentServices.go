package services

import (
	"database/sql"
	"errors"
	"project/database"
	"project/models"
)

func GetStudents() ([]models.Student, error) {
	rows, err := database.DB.Query(
		"SELECT id, name, parent_number, class_id, birthday FROM students",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.Student

	for rows.Next() {
		var student models.Student
		if err := rows.Scan(
			&student.ID,
			&student.Name,
			&student.Parent_number,
			&student.ClassID,
			&student.Birthday,
		); err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, nil
}

func GetStudentID(id int) (models.Student, error) {
	var student models.Student

	err := database.DB.QueryRow(
		"SELECT id, name,parent_number, class_id, birthday FROM students WHERE id = $1",
		id,
	).Scan(
		&student.ID,
		&student.Name,
		&student.Parent_number,
		&student.ClassID,
		&student.Birthday,
	)

	if err == sql.ErrNoRows {
		return models.Student{}, errors.New("student not found")
	}

	if err != nil {
		return models.Student{}, err
	}

	return student, nil
}

func CreateStudent(student models.Student) (models.Student, error) {
	err := database.DB.QueryRow(
		"INSERT INTO students (name, parent_number, class_id, birthday) VALUES ($1, $2, $3, $4) RETURNING id",
		student.Name,
		student.Parent_number,
		student.ClassID,
		student.Birthday,
	).Scan(&student.ID)

	if err != nil {
		return models.Student{}, err
	}

	return student, nil
}

func DeleteStudent(id int) error {
	result, err := database.DB.Exec(
		"DELETE FROM students WHERE id = $1",
		id,
	)

	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("student not found")
	}

	return nil
}

func ReplaceStudent(id int, updated models.Student) (models.Student, error) {
	result, err := database.DB.Exec(
		"UPDATE students SET name = $1, parent_number = $2, class_id = $3, birthday = $4 WHERE id = $5",
		updated.Name,
		updated.Parent_number,
		updated.ClassID,
		updated.Birthday,
		id,
	)

	if err != nil {
		return models.Student{}, err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return models.Student{}, errors.New("student not found")
	}

	updated.ID = id
	return updated, nil
}

func UpdateStudent(id int, data map[string]interface{}) (models.Student, error) {
	var name string
	var parentNumber string
	var classID int
	var birthday string

	if v, ok := data["name"].(string); ok {
		name = v
	}
	if v, ok := data["parent_number"].(string); ok {
		parentNumber = v
	}
	if v, ok := data["class_id"].(float64); ok {
		classID = int(v)
	}
	if v, ok := data["birthday"].(string); ok {
		birthday = v
	}

	var updated models.Student

	err := database.DB.QueryRow(
		`UPDATE students 
		 SET name = $1, parent_number = $2, class_id = $3, birthday = $4
		 WHERE id = $5
		 RETURNING id, name,parent_number, class_id, birthday`,
		name,
		parentNumber,
		classID,
		birthday,
		id,
	).Scan(
		&updated.ID,
		&updated.Name,
		&updated.Parent_number,
		&updated.ClassID,
		&updated.Birthday,
	)

	if err != nil {
		return models.Student{}, errors.New("student not found")
	}

	return updated, nil
}

func GetStudentGrades(studentID int) (map[string]interface{}, error) {
	var studentName, className string
	err := database.DB.QueryRow(`
        SELECT s.name, c.name 
        FROM students s
        JOIN classes c ON s.class_id = c.id
        WHERE s.id = $1
    `, studentID).Scan(&studentName, &className)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("student not found")
		}
		return nil, err
	}

	rows, err := database.DB.Query(`
        SELECT 
            a.date,
            sub.name AS subject_name,
            g.grade_value,
            a.was_present
        FROM attendance a
        JOIN schedule sc ON a.schedule_id = sc.id
        JOIN subjects sub ON sc.subject_id = sub.id
        LEFT JOIN grades g ON a.id = g.attendance_id
        WHERE a.student_id = $1
        ORDER BY a.date DESC, sc.lesson_number
    `, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var grades []map[string]interface{}
	for rows.Next() {
		var date string
		var subject string
		var gradeValue sql.NullFloat64
		var wasPresent bool

		if err := rows.Scan(&date, &subject, &gradeValue, &wasPresent); err != nil {
			return nil, err
		}

		grade := map[string]interface{}{
			"date":        date,
			"subject":     subject,
			"was_present": wasPresent,
		}
		if gradeValue.Valid {
			grade["grade"] = gradeValue.Float64
		} else {
			grade["grade"] = nil
		}
		grades = append(grades, grade)
	}

	result := map[string]interface{}{
		"student_id":   studentID,
		"student_name": studentName,
		"class_name":   className,
		"grades":       grades,
	}
	return result, nil
}

func GetTopStudents(limit int) ([]map[string]interface{}, error) {
    rows, err := database.DB.Query(`
        SELECT 
            s.id,
            s.name,
            c.name AS class_name,
            COALESCE(AVG(g.grade_value), 0) AS avg_grade
        FROM students s
        JOIN classes c ON s.class_id = c.id
        LEFT JOIN attendance a ON s.id = a.student_id
        LEFT JOIN grades g ON a.id = g.attendance_id
        GROUP BY s.id, s.name, c.name
        ORDER BY avg_grade DESC
        LIMIT $1
    `, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var topStudents []map[string]interface{}
    for rows.Next() {
        var id int
        var name, className string
        var avgGrade float64
        if err := rows.Scan(&id, &name, &className, &avgGrade); err != nil {
            return nil, err
        }
        topStudents = append(topStudents, map[string]interface{}{
            "student_id":   id,
            "student_name": name,
            "class_name":   className,
            "average_grade": avgGrade,
        })
    }
    return topStudents, nil
}