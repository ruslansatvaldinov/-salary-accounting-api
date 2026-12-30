package handlers

import (
	"context"
	"strconv"

	"finalProject/internal/models"
	"finalProject/internal/responses"
	"finalProject/internal/services"

	"github.com/gofiber/fiber/v2"
)

type DepartmentHandler struct {
	departmentSvc services.DepartmentService
}

func NewDepartmentHandler(departmentSvc services.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{departmentSvc: departmentSvc}
}

func (h *DepartmentHandler) GetAllDepartments(c *fiber.Ctx) error {
	result, err := h.departmentSvc.GetAllDepartments(context.Background(), c.QueryInt("page", 1), c.QueryInt("limit", 10), c.Query("search"))
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}
	return responses.Success(c, result)
}

func (h *DepartmentHandler) GetDepartment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	dep, err := h.departmentSvc.GetDepartment(context.Background(), id)
	if err != nil {
		return responses.Error(c, 404, err.Error())
	}
	return responses.Success(c, dep)
}

func (h *DepartmentHandler) CreateDep(c *fiber.Ctx) error {
	var dep models.Department
	if err := c.BodyParser(&dep); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	created, err := h.departmentSvc.CreateDepartment(context.Background(), dep)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.SuccessStatus(c, fiber.StatusCreated, created)
}

func (h *DepartmentHandler) PutDepartment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	var dep models.Department
	if err := c.BodyParser(&dep); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := h.departmentSvc.UpdateDepartmentPUT(context.Background(), id, dep)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, updated)
}

func (h *DepartmentHandler) UpdateDep(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := h.departmentSvc.UpdateDepartment(context.Background(), id, data)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, updated)
}

func (h *DepartmentHandler) DeleteDepartment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	if err := h.departmentSvc.DeleteDepartment(context.Background(), id); err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}
