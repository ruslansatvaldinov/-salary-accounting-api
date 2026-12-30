package handlers

import (
	"log"

	"github.com/gofiber/contrib/websocket"
)

var clients = make(map[*websocket.Conn]bool) //мапа для хранения подключенных клиентов
var broadcast = make(chan []byte) // мапа для хранения сообщений, которые нужно отправить всем клиентам

func init() {
	go func() {
		for message := range broadcast {
			for client := range clients {
				if err := client.WriteMessage(websocket.TextMessage, message); err != nil {
					log.Println("websocket write error:", err)
					client.Close()
					delete(clients, client)
				}
			}
		}
	}()
}

func WebSocket(c *websocket.Conn) {
	clients[c] = true
	defer func() {
		delete(clients, c)
		c.Close()
	}()

	for {
		_, message, err := c.ReadMessage()
		if err != nil {
			break
		}
		broadcast <- message
	}
}
