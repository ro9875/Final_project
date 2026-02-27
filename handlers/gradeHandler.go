package handlers

import (
	"project/models"
	"project/responses"
	"project/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetGrades(c *fiber.Ctx) error {
	grades, err := services.GetGrades()
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > len(grades) {
		limit = len(grades)
	}

	return responses.Success(c, grades[:limit])
}

func GetGradeID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	grade, err := services.GetGradeID(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, grade)
}

func CreateGrade(c *fiber.Ctx) error {
	var grade models.Grade
	if err := c.BodyParser(&grade); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createdGrade, err := services.CreateGrade(grade)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, createdGrade)
}

func DeleteGrade(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	if err := services.DeleteGrade(id); err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(204)
}

func ReplaceGrade(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var updated models.Grade
	if err := c.BodyParser(&updated); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	grade, err := services.ReplaceGrade(id, updated)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, grade)
}

func UpdateGrade(c *fiber.Ctx) error {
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

	grade, err := services.UpdateGrade(id, data)
	if err != nil {
		return responses.Error(c, 404, "grade not found")
	}

	return responses.Success(c, grade)
}
