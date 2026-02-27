package handlers

import (
	"project/models"
	"project/responses"
	"project/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetSubjects(c *fiber.Ctx) error {
	subjects, err := services.GetSubjects()
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > len(subjects) {
		limit = len(subjects)
	}

	return responses.Success(c, subjects[:limit])
}

func GetSubjectID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	subject, err := services.GetSubjectID(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, subject)
}

func CreateSubject(c *fiber.Ctx) error {
	var subject models.Subject
	if err := c.BodyParser(&subject); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createdSubject, err := services.CreateSubject(subject)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, createdSubject)
}

func DeleteSubject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	if err := services.DeleteSubject(id); err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(204)
}

func ReplaceSubject(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var updated models.Subject
	if err := c.BodyParser(&updated); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	subject, err := services.ReplaceSubject(id, updated)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, subject)
}

func UpdateSubject(c *fiber.Ctx) error {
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

	subject, err := services.UpdateSubject(id, data)
	if err != nil {
		return responses.Error(c, 404, "subject not found")
	}

	return responses.Success(c, subject)
}

func GetTeachersBySubjectID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	teachers, err := services.GetTeachersBySubjectID(id)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, teachers)
}
