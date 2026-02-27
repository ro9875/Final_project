package routes

import (
	"log"
	"project/handlers"

	"github.com/gofiber/fiber/v2"
)

func GradeRoutes(app *fiber.App) {
	grades := app.Group("/grades")

	grades.Use(func(c *fiber.Ctx) error {
		log.Println("Grades route")
		return c.Next()
	})

	grades.Get("/", handlers.GetGrades)
	grades.Get("/:id", handlers.GetGradeID)
	grades.Patch("/:id", handlers.UpdateGrade)
	grades.Post("/", handlers.CreateGrade)
	grades.Delete("/:id", handlers.DeleteGrade)
	grades.Put("/:id", handlers.ReplaceGrade)
}
