package routes

import (
	"finalProject/internal/handlers"

	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)
// api/v1/ws - endpopint for websocket connections
func WebSocketRoutes(api fiber.Router) {
	api.Get("/ws", websocket.New(handlers.WebSocket))
}
