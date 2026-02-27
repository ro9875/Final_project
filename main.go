package main

import (
	"log"
	"project/database"
	"project/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {
	database.Connect()

	app := fiber.New()

	app.Use(func(c *fiber.Ctx) error {
		log.Printf("[%s] %s", c.Method(), c.Path())
		return c.Next()
	})

	routes.AttendanceRoutes(app)
	routes.ClassRoutes(app)
	routes.GradeRoutes(app)
	routes.ScheduleRoutes(app)
	routes.StudentRoutes(app)
	routes.SubjectRoutes(app)
	routes.TeacherRoutes(app)

	app.Listen(":4444")
}
