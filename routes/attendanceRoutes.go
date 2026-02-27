package routes

import (
	"log"
	"project/handlers"

	"github.com/gofiber/fiber/v2"
)

func AttendanceRoutes(app *fiber.App) {
	attendance := app.Group("/attendance")

	attendance.Use(func(c *fiber.Ctx) error {
		log.Println("Attendance route")
		return c.Next()
	})

	attendance.Get("/", handlers.GetAttendances)
	attendance.Get("/:id", handlers.GetAttendanceID)

	attendance.Get("/student/:id", handlers.GetAttendanceByStudentID)

	attendance.Patch("/:id", handlers.UpdateAttendance)
	attendance.Post("/", handlers.CreateAttendance)
	attendance.Delete("/:id", handlers.DeleteAttendance)
	attendance.Put("/:id", handlers.ReplaceAttendance)

}
