package handler

import (
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"vitallink/src/infrastructure/auth"
	ws "vitallink/src/infrastructure/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Allow all origins in development.
	// In production: validate r.Header.Get("Origin") against an allowlist.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// WebSocketHandler upgrades an HTTP connection to WebSocket and registers the
// authenticated client in the hub so it can receive real-time events.
//
// WebSocket is RECEIVE-ONLY for clients.  All mutations go through the REST API
// (NurseHandler / DoctorHandler), which then calls hub.Publish() to push events
// to connected clients.
type WebSocketHandler struct {
	hub *ws.Hub
}

func NewWebSocketHandler(hub *ws.Hub) *WebSocketHandler {
	return &WebSocketHandler{hub: hub}
}

// ServeWS godoc
//
//	GET /ws
//	Headers: Authorization: Bearer <JWT>  OR  ?token=<JWT>
//
// Validates the JWT, upgrades the connection and registers the client.
func (h *WebSocketHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS] upgrade error userID=%s: %v", user.ID, err)
		return
	}

	client := &ws.Client{
		ID:     uuid.New().String(),
		UserID: user.ID,
		Role:   user.Role,
		Hub:    h.hub,
		Conn:   conn,
		Send:   make(chan []byte, 256),
	}

	h.hub.Register(client)

	// One goroutine writes events from the hub, another reads pings/disconnects
	go client.WritePump()
	go client.ReadPump()
}
