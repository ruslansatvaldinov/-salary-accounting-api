package routes

import (
	"finalProject/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func ProjectRoutes(app fiber.Router, h *handlers.ProjectHandler) {
	pr := app.Group("/projects")
	pr.Get("/", h.GetAllProjects)
	pr.Post("/", h.CreateProject)
	pr.Get("/:id", h.GetProject)
	pr.Delete("/:id", h.DeleteProject)
	pr.Put("/:id", h.PutProject)
	pr.Patch("/:id", h.PatchProject)
}
