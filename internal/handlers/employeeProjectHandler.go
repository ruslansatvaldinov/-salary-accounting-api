package handlers

import (
	"context"
	"strconv"

	"finalProject/internal/models"
	"finalProject/internal/responses"
	"finalProject/internal/services"

	"github.com/gofiber/fiber/v2"
)

type EmployeeProjectHandler struct {
	employeeProjectSvc services.EmployeeProjectService
}

func NewEmployeeProjectHandler(employeeProjectSvc services.EmployeeProjectService) *EmployeeProjectHandler {
	return &EmployeeProjectHandler{employeeProjectSvc: employeeProjectSvc}
}

func (h *EmployeeProjectHandler) AddEmployeeToProject(c *fiber.Ctx) error {
	var ep models.EmployeeProject
	if err := c.BodyParser(&ep); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	created, err := h.employeeProjectSvc.AddEmployeeToProject(context.Background(), ep)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.SuccessStatus(c, fiber.StatusCreated, created)
}

func (h *EmployeeProjectHandler) GetEmployeeProjects(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	result, err := h.employeeProjectSvc.GetProjectsByEmployee(context.Background(), id)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, result)
}

func (h *EmployeeProjectHandler) GetProjectEmployees(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	result, err := h.employeeProjectSvc.GetEmployeesByProject(context.Background(), id)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, result)
}

func (h *EmployeeProjectHandler) DeleteEmployeeProject(c *fiber.Ctx) error {
	employeeID, err := strconv.Atoi(c.Params("employee_id"))
	if err != nil {
		return responses.Error(c, 400, "invalid employee_id")
	}
	projectID, err := strconv.Atoi(c.Params("project_id"))
	if err != nil {
		return responses.Error(c, 400, "invalid project_id")
	}
	if err := h.employeeProjectSvc.RemoveEmployeeFromProject(context.Background(), employeeID, projectID); err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}
