package routes

import (
	"log"
	"project/handlers"

	"github.com/gofiber/fiber/v2"
)

func ScheduleRoutes(app *fiber.App) {
	schedule := app.Group("/schedule")

	schedule.Use(func(c *fiber.Ctx) error {
		log.Println("Schedule route")
		return c.Next()
	})

	schedule.Get("/", handlers.GetSchedules)
	schedule.Get("/:id", handlers.GetScheduleID)
	schedule.Patch("/:id", handlers.UpdateSchedule)
	schedule.Post("/", handlers.CreateSchedule)
	schedule.Delete("/:id", handlers.DeleteSchedule)
	schedule.Put("/:id", handlers.ReplaceSchedule)
}
