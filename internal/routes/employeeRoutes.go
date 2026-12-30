package routes

import (
	"finalProject/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func EmployeeRoutes(app fiber.Router, h *handlers.EmployeeHandler) {
	emp := app.Group("/employees")
	emp.Post("/", h.CreateEmployee)
	emp.Get("/", h.GetAllEmployees)
	emp.Get("/:id", h.GetEmployee)
	emp.Delete("/:id", h.DeleteEmployee)
	emp.Put("/:id", h.PutEmployee)
	emp.Patch("/:id", h.PatchEmployee)
}
