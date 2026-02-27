package handlers

import (
	"project/models"
	"project/responses"
	"project/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func GetSchedules(c *fiber.Ctx) error {
	schedules, err := services.GetSchedules()
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	limitStr := c.Query("limit")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > len(schedules) {
		limit = len(schedules)
	}

	return responses.Success(c, schedules[:limit])
}

func GetScheduleID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	schedule, err := services.GetScheduleID(id)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, schedule)
}

func CreateSchedule(c *fiber.Ctx) error {
	var schedule models.Schedule
	if err := c.BodyParser(&schedule); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	createdSchedule, err := services.CreateSchedule(schedule)
	if err != nil {
		return responses.Error(c, 500, "internal server error")
	}

	return responses.Success(c, createdSchedule)
}

func DeleteSchedule(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "invalid id",
		})
	}

	if err := services.DeleteSchedule(id); err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(204)
}

func ReplaceSchedule(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}

	var updated models.Schedule
	if err := c.BodyParser(&updated); err != nil {
		return responses.Error(c, 400, "invalid json")
	}

	schedule, err := services.ReplaceSchedule(id, updated)
	if err != nil {
		return responses.Error(c, 404, "error")
	}

	return responses.Success(c, schedule)
}

func UpdateSchedule(c *fiber.Ctx) error {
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

	schedule, err := services.UpdateSchedule(id, data)
	if err != nil {
		return responses.Error(c, 404, "schedule not found")
	}

	return responses.Success(c, schedule)
}
