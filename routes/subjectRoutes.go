package routes

import (
	"log"
	"project/handlers"

	"github.com/gofiber/fiber/v2"
)

func SubjectRoutes(app *fiber.App) {
	subjects := app.Group("/subjects")

	subjects.Use(func(c *fiber.Ctx) error {
		log.Println("Subjects route")
		return c.Next()
	})

	subjects.Get("/", handlers.GetSubjects)
	subjects.Get("/:id", handlers.GetSubjectID)

	subjects.Get("/:id/teachers", handlers.GetTeachersBySubjectID)

	subjects.Patch("/:id", handlers.UpdateSubject)
	subjects.Post("/", handlers.CreateSubject)
	subjects.Delete("/:id", handlers.DeleteSubject)
	subjects.Put("/:id", handlers.ReplaceSubject)
}
