package websocket

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
	"vitallink/src/domain/model"
)

const (
	writeWait      = 10 * time.Second    // max time to write a message to the peer
	pongWait       = 60 * time.Second    // max time to wait for the next pong
	pingPeriod     = (pongWait * 9) / 10 // send pings at this interval
	maxMessageSize = 512                 // clients only send pings, keep it small
)

// Client represents a single active WebSocket connection with its authentication context.
// The connection is receive-only for clients: events flow server → client only.
// The server uses the JWT user_id/role embedded in this struct to route events correctly.
type Client struct {
	ID     string         // unique connection ID (UUID)
	UserID string         // authenticated user_id from JWT
	Role   model.UserRole // role determines which events the client receives
	Hub    *Hub
	Conn   *websocket.Conn
	Send   chan []byte // buffered outgoing message channel (hub → client)
}

// ReadPump keeps the connection alive by handling pings/pongs and detecting
// disconnections.  Clients MUST NOT send domain commands over WebSocket —
// use the REST API for all mutations.
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.Unregister(c)
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		// Drain incoming frames; the only valid frames are pong control frames
		// (handled by the pong handler above) and connection-close frames.
		if _, _, err := c.Conn.ReadMessage(); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("[Client] read error userID=%s: %v", c.UserID, err)
			}
			break
		}
	}
}

// WritePump pumps events from the hub into the WebSocket connection.
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub closed the channel
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Flush any queued messages in the same write frame
			n := len(c.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte("\n"))
				w.Write(<-c.Send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
