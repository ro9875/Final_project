package handlers

import (
	"project/models"
	"project/responses"
	"project/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetTeachers(c *fiber.Ctx) error {
	teachers, err := services.GetTeachers()
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > len(teachers) {
		limit = len(teachers)
	}

	return responses.Success(c, teachers[:limit])
}

func GetTeacherID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	teacher, err := services.GetTeacherID(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, teacher)
}

func CreateTeacher(c *fiber.Ctx) error {
	var teacher models.Teacher
	if err := c.BodyParser(&teacher); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createdTeacher, err := services.CreateTeacher(teacher)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, createdTeacher)
}

func DeleteTeacher(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	if err := services.DeleteTeacher(id); err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(204)
}

func ReplaceTeacher(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var updated models.Teacher
	if err := c.BodyParser(&updated); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	teacher, err := services.ReplaceTeacher(id, updated)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, teacher)
}

func UpdateTeacher(c *fiber.Ctx) error {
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

	teacher, err := services.UpdateTeacher(id, data)
	if err != nil {
		return responses.Error(c, 404, "teacher not found")
	}

	return responses.Success(c, teacher)
}

func GetSubjectsByTeacherID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	data, err := services.GetSubjectsByTeacherID(id)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}
	return responses.Success(c, data)
}
