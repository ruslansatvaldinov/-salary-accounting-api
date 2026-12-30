package handlers

import (
	"context"
	"strconv"

	"finalProject/internal/models"
	"finalProject/internal/responses"
	"finalProject/internal/services"

	"github.com/gofiber/fiber/v2"
)

type EmployeeHandler struct {
	employeeSvc services.EmployeeService
}

func NewEmployeeHandler(employeeSvc services.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{employeeSvc: employeeSvc}
}

func (h *EmployeeHandler) GetAllEmployees(c *fiber.Ctx) error {
	result, err := h.employeeSvc.GetAllEmployees(context.Background(), c.QueryInt("page", 1), c.QueryInt("limit", 10), c.Query("search"), c.QueryInt("department_id", 0))
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}
	return responses.Success(c, result)
}

func (h *EmployeeHandler) GetEmployee(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	emp, err := h.employeeSvc.GetEmployee(context.Background(), id)
	if err != nil {
		return responses.Error(c, 404, err.Error())
	}
	return responses.Success(c, emp)
}

func (h *EmployeeHandler) CreateEmployee(c *fiber.Ctx) error {
	var emp models.Employee
	if err := c.BodyParser(&emp); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	created, err := h.employeeSvc.CreateEmployee(context.Background(), emp)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.SuccessStatus(c, fiber.StatusCreated, created)
}

func (h *EmployeeHandler) PutEmployee(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	var emp models.Employee
	if err := c.BodyParser(&emp); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := h.employeeSvc.UpdateEmployeePUT(context.Background(), id, emp)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, updated)
}

func (h *EmployeeHandler) PatchEmployee(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := h.employeeSvc.UpdateEmployee(context.Background(), id, data)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, updated)
}

func (h *EmployeeHandler) DeleteEmployee(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	if err := h.employeeSvc.DeleteEmployee(context.Background(), id); err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}
