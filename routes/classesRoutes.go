package routes

import (
	"log"
	"project/handlers"

	"github.com/gofiber/fiber/v2"
)

func ClassRoutes(app *fiber.App) {
	classes := app.Group("/classes")

	classes.Use(func(c *fiber.Ctx) error {
		log.Println("Classes route")
		return c.Next()
	})

	classes.Get("/", handlers.GetClasses)
	classes.Get("/:id", handlers.GetClassID)

	classes.Get("/:id/students", handlers.GetStudentsByClassID)

	classes.Patch("/:id", handlers.UpdateClass)
	classes.Post("/", handlers.CreateClass)
	classes.Delete("/:id", handlers.DeleteClass)
	classes.Put("/:id", handlers.ReplaceClass)
}
