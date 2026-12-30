package handlers

import (
	"context"
	"strconv"

	"finalProject/internal/models"
	"finalProject/internal/responses"
	"finalProject/internal/services"

	"github.com/gofiber/fiber/v2"
)

type AccrualHandler struct {
	accrualSvc services.AccrualService
}

func NewAccrualHandler(accrualSvc services.AccrualService) *AccrualHandler {
	return &AccrualHandler{accrualSvc: accrualSvc}
}

func (h *AccrualHandler) GetAllAccruals(c *fiber.Ctx) error {
	result, err := h.accrualSvc.GetAllAccruals(context.Background(), c.QueryInt("page", 1), c.QueryInt("limit", 10), c.Query("type"))
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}
	return responses.Success(c, result)
}

func (h *AccrualHandler) GetAccrual(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	accrual, err := h.accrualSvc.GetAccrual(context.Background(), id)
	if err != nil {
		return responses.Error(c, 404, err.Error())
	}
	return responses.Success(c, accrual)
}

func (h *AccrualHandler) GetEmployeeAccruals(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	result, err := h.accrualSvc.GetAccrualsByEmployee(context.Background(), id)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, result)
}

func (h *AccrualHandler) CreateAccrual(c *fiber.Ctx) error {
	var accrual models.Accrual
	if err := c.BodyParser(&accrual); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	created, err := h.accrualSvc.CreateAccrual(context.Background(), accrual)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.SuccessStatus(c, fiber.StatusCreated, created)
}

func (h *AccrualHandler) PutAccrual(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	var accrual models.Accrual
	if err := c.BodyParser(&accrual); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := h.accrualSvc.UpdateAccrualPUT(context.Background(), id, accrual)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, updated)
}

func (h *AccrualHandler) PatchAccrual(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := h.accrualSvc.UpdateAccrual(context.Background(), id, data)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, updated)
}

func (h *AccrualHandler) DeleteAccrual(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	if err := h.accrualSvc.DeleteAccrual(context.Background(), id); err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}
