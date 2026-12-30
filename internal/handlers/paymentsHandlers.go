package handlers

import (
	"context"
	"strconv"
	"time"

	"finalProject/internal/models"
	"finalProject/internal/responses"
	"finalProject/internal/services"

	"github.com/gofiber/fiber/v2"
)

type PaymentHandler struct {
	paymentSvc services.PaymentService
}

func NewPaymentHandler(paymentSvc services.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentSvc: paymentSvc}
}

type PaymentRequest struct {
	EmployeeID  int     `json:"employee_id"`
	PaymentDate string  `json:"payment_date"`
	Amount      float64 `json:"amount"`
	Method      string  `json:"method"`
}

func (h *PaymentHandler) GetAllPayments(c *fiber.Ctx) error {
	result, err := h.paymentSvc.GetAllPayments(context.Background(), c.QueryInt("page", 1), c.QueryInt("limit", 10), c.Query("method"))
	if err != nil {
		return responses.Error(c, 500, err.Error())
	}
	return responses.Success(c, result)
}

func (h *PaymentHandler) GetPayment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	payment, err := h.paymentSvc.GetPayment(context.Background(), id)
	if err != nil {
		return responses.Error(c, 404, err.Error())
	}
	return responses.Success(c, payment)
}

func (h *PaymentHandler) GetEmployeePayments(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	result, err := h.paymentSvc.GetPaymentsByEmployee(context.Background(), id)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, result)
}

func (h *PaymentHandler) CreatePayment(c *fiber.Ctx) error {
	payment, err := parsePaymentRequest(c)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	created, err := h.paymentSvc.CreatePayment(context.Background(), payment)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.SuccessStatus(c, fiber.StatusCreated, created)
}

func (h *PaymentHandler) PutPayment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	payment, err := parsePaymentRequest(c)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	updated, err := h.paymentSvc.UpdatePaymentPUT(context.Background(), id, payment)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, updated)
}

func (h *PaymentHandler) PatchPayment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	var data map[string]interface{}
	if err := c.BodyParser(&data); err != nil {
		return responses.Error(c, 400, "invalid json")
	}
	updated, err := h.paymentSvc.UpdatePayment(context.Background(), id, data)
	if err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return responses.Success(c, updated)
}

func (h *PaymentHandler) DeletePayment(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return responses.Error(c, 400, "invalid id")
	}
	if err := h.paymentSvc.DeletePayment(context.Background(), id); err != nil {
		return responses.Error(c, 400, err.Error())
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func parsePaymentRequest(c *fiber.Ctx) (models.Payment, error) {
	var req PaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return models.Payment{}, err
	}
	date, err := time.Parse("2006-01-02", req.PaymentDate)
	if err != nil {
		return models.Payment{}, err
	}
	return models.Payment{
		EmployeeID:  req.EmployeeID,
		PaymentDate: date,
		Amount:      req.Amount,
		Method:      req.Method,
	}, nil
}

