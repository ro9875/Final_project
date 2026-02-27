package routes

import (
	"log"
	"project/handlers"

	"github.com/gofiber/fiber/v2"
)

func TeacherRoutes(app *fiber.App) {

	teachers := app.Group("/teachers")

	teachers.Use(func(c *fiber.Ctx) error {
		log.Println("Teachers route")
		return c.Next()
	})

	teachers.Get("/", handlers.GetTeachers)
	teachers.Get("/:id/subjects", handlers.GetSubjectsByTeacherID)
	teachers.Get("/:id", handlers.GetTeacherID)
	teachers.Patch("/:id", handlers.UpdateTeacher)
	teachers.Post("/", handlers.CreateTeacher)
	teachers.Delete("/:id", handlers.DeleteTeacher)
	teachers.Put("/:id", handlers.ReplaceTeacher)
}
