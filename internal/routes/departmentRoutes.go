package routes

import (
	"finalProject/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func DepartmentRoutes(app fiber.Router, h *handlers.DepartmentHandler) {
	deps := app.Group("/departments")
	deps.Get("/", h.GetAllDepartments)
	deps.Post("/", h.CreateDep)
	deps.Get("/:id", h.GetDepartment)
	deps.Delete("/:id", h.DeleteDepartment)
	deps.Put("/:id", h.PutDepartment)
	deps.Patch("/:id", h.UpdateDep)
}
