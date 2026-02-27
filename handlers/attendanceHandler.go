package handlers

import (
	"project/models"
	"project/responses"
	"project/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetAttendances(c *fiber.Ctx) error {
	attendances, err := services.GetAttendances()
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > len(attendances) {
		limit = len(attendances)
	}

	return responses.Success(c, attendances[:limit])
}

func GetAttendanceID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	att, err := services.GetAttendanceID(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, att)
}

func GetAttendanceByStudentID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	attendances, err := services.GetAttendanceByStudentID(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, attendances)
}

func CreateAttendance(c *fiber.Ctx) error {
	var att models.Attendance
	if err := c.BodyParser(&att); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createdAtt, err := services.CreateAttendance(att)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, createdAtt)
}

func DeleteAttendance(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	if err := services.DeleteAttendance(id); err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(204)
}

func ReplaceAttendance(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var updated models.Attendance
	if err := c.BodyParser(&updated); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	att, err := services.ReplaceAttendance(id, updated)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, att)
}

func UpdateAttendance(c *fiber.Ctx) error {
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

	att, err := services.UpdateAttendance(id, data)
	if err != nil {
		return responses.Error(c, 404, "attendance not found")
	}

	return responses.Success(c, att)
}
