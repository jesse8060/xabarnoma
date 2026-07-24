package websocket

import (
	"time"

	"github.com/gofiber/contrib/websocket"
)

const (
	pingPeriod = 54 * time.Second
)

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {

		case message, ok := <-c.Send:
			if !ok {
				c.Conn.WriteMessage(
					websocket.CloseMessage,
					[]byte{},
				)

				return
			}

			err := c.Conn.WriteMessage(
				websocket.TextMessage,
				message,
			)

			if err != nil {
				return
			}

		case <-ticker.C:
			err := c.Conn.WriteMessage(
				websocket.PingMessage,
				nil,
			)

			if err != nil {
				return
			}
		}
	}
}
