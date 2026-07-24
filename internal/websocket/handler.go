package websocket

import (
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

// HandleConnection upgrades the request to a WebSocket connection and registers the client with the hub.
//
//	@Summary		WebSocket connection
//	@Description	Upgrades to a WebSocket connection (requires a standard WebSocket handshake, not directly callable from Swagger UI).
//	@Tags			websocket
//	@Router			/ws [get]
func HandleConnection(hub *Hub, readBufSize, writeBufSize int) fiber.Handler {
	upgradeConfig := websocket.Config{
		ReadBufferSize:  readBufSize,
		WriteBufferSize: writeBufSize,
	}

	return websocket.New(func(conn *websocket.Conn) {
		client := &Client{
			ID:   "some-id",
			Conn: conn,
			Send: make(chan []byte, 256),
			Hub:  hub,
		}

		hub.Register <- client

		go client.writePump()
		client.readPump()
	}, upgradeConfig)
}
