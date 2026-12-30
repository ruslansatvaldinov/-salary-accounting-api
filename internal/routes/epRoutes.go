package routes

import (
	"finalProject/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func EmployeeProjectRoutes(app fiber.Router, h *handlers.EmployeeProjectHandler) {
	ep := app.Group("/employee-projects")
	ep.Post("/", h.AddEmployeeToProject)
	ep.Delete("/:employee_id/:project_id", h.DeleteEmployeeProject)

	app.Get("/employees/:id/projects", h.GetEmployeeProjects)
	app.Get("/projects/:id/employees", h.GetProjectEmployees)
}
