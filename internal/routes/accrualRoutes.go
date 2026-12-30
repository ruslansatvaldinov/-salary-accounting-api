package routes

import (
	"finalProject/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func AccrualRoutes(app fiber.Router, h *handlers.AccrualHandler) {
	ac := app.Group("/accruals")
	ac.Get("/", h.GetAllAccruals)
	ac.Get("/:id", h.GetAccrual)
	ac.Post("/", h.CreateAccrual)
	ac.Put("/:id", h.PutAccrual)
	ac.Patch("/:id", h.PatchAccrual)
	ac.Delete("/:id", h.DeleteAccrual)

	app.Get("/employees/:id/accruals", h.GetEmployeeAccruals)
}
