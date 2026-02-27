package routes

import (
	"log"
	"project/handlers"

	"github.com/gofiber/fiber/v2"
)

func StudentRoutes(app *fiber.App) {
	students := app.Group("/students")

	students.Use(func(c *fiber.Ctx) error {
		log.Println("Students route")
		return c.Next()
	})

	students.Get("/", handlers.GetStudents)

	students.Get("/top", handlers.GetTopStudents)

	students.Get("/:id", handlers.GetStudentID)

	students.Get("/:id/grades", handlers.GetStudentGrades)

	students.Patch("/:id", handlers.UpdateStudent)
	students.Post("/", handlers.CreateStudent)
	students.Delete("/:id", handlers.DeleteStudent)
	students.Put("/:id", handlers.ReplaceStudent)
}
