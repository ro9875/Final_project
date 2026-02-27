package handlers

import (
	"project/models"
	"project/responses"
	"project/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetStudents(c *fiber.Ctx) error {
	students, err := services.GetStudents()
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > len(students) {
		limit = len(students)
	}

	return responses.Success(c, students[:limit])
}

func GetStudentID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	student, err := services.GetStudentID(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, student)
}

func CreateStudent(c *fiber.Ctx) error {
	var student models.Student
	if err := c.BodyParser(&student); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createdStudent, err := services.CreateStudent(student)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, createdStudent)
}

func DeleteStudent(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	if err := services.DeleteStudent(id); err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(204)
}

func ReplaceStudent(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var updated models.Student
	if err := c.BodyParser(&updated); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	student, err := services.ReplaceStudent(id, updated)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, student)
}

func UpdateStudent(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	if len(data) == 0 {
		return responses.Error(c, 400, "empty body")
	}

	student, err := services.UpdateStudent(id, data)
	if err != nil {
		return responses.Error(c, 404, "student not found")
	}

	return responses.Success(c, student)
}

func GetStudentGrades(c *fiber.Ctx) error {
    id, err := strconv.Atoi(c.Params("id"))
    if err != nil {
        return responses.Error(c, 400, "invalid id")
    }

    data, err := services.GetStudentGrades(id)
    if err != nil {
        if err.Error() == "student not found" {
            return responses.Error(c, 404, "student not found")
        }
        return responses.Error(c, 500, "internal server error")
    }

    return responses.Success(c, data)
}

func GetTopStudents(c *fiber.Ctx) error {
    limitStr := c.Query("limit", "10")
    limit, err := strconv.Atoi(limitStr)
    if err != nil || limit <= 0 {
        limit = 10
    }

    students, err := services.GetTopStudents(limit)
    if err != nil {
        return responses.Error(c, 500, "internal server error")
    }

    return responses.Success(c, students)
}