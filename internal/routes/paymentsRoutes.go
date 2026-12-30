package routes

import (
	"finalProject/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func PaymentRoutes(app fiber.Router, h *handlers.PaymentHandler) {
	p := app.Group("/payments")
	p.Get("/", h.GetAllPayments)
	p.Get("/:id", h.GetPayment)
	p.Post("/", h.CreatePayment)
	p.Put("/:id", h.PutPayment)
	p.Patch("/:id", h.PatchPayment)
	p.Delete("/:id", h.DeletePayment)

	app.Get("/employees/:id/payments", h.GetEmployeePayments)
}
