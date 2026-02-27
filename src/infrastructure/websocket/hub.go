package websocket

import (
	"encoding/json"
	"log"
	"sync"

	"vitallink/src/domain/model"
)

// roleMessage carries a broadcast payload targeted to a specific user role.
type roleMessage struct {
	Role    model.UserRole
	Message []byte
}

// Hub manages all active WebSocket client connections and event routing.
// It implements domain/port.EventPublisher so the application layer can
// publish events without importing infrastructure details (DIP).
//
// Routing rules:
//   - model.PacienteEstadoEvent  → all connected doctors and admins
//   - model.DoctorEvent          → all connected nurses and admins
type Hub struct {
	mu sync.RWMutex

	// clients tracks every live connection
	clients map[*Client]bool

	// userClients maps user_id → client for targeted sends
	userClients map[string]*Client

	broadcast     chan []byte
	broadcastRole chan roleMessage
	register      chan *Client
	unregister    chan *Client
}

// NewHub creates an idle hub.  Call Run() in a goroutine before use.
func NewHub() *Hub {
	return &Hub{
		clients:       make(map[*Client]bool),
		userClients:   make(map[string]*Client),
		broadcast:     make(chan []byte, 256),
		broadcastRole: make(chan roleMessage, 256),
		register:      make(chan *Client),
		unregister:    make(chan *Client),
	}
}

// Run is the hub's event loop.  Must be called in a goroutine.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.userClients[client.UserID] = client
			h.mu.Unlock()
			log.Printf("[Hub] + connected  userID=%s role=%s", client.UserID, client.Role)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				delete(h.userClients, client.UserID)
				close(client.Send)
			}
			h.mu.Unlock()
			log.Printf("[Hub] - disconnected userID=%s", client.UserID)

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				h.trySend(client, message)
			}
			h.mu.RUnlock()

		case rm := <-h.broadcastRole:
			h.mu.RLock()
			for client := range h.clients {
				if client.Role == rm.Role {
					h.trySend(client, rm.Message)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// ── EventPublisher implementation ────────────────────────────────────────────

// Publish implements domain/port.EventPublisher.
// It is fire-and-forget: failures are logged but never propagate to the caller.
//
//   - PacienteEstadoEvent → notified doctors + admins
//   - DoctorEvent         → notified nurses + admins
func (h *Hub) Publish(event interface{}) error {
	switch e := event.(type) {
	case model.PacienteEstadoEvent:
		data, err := json.Marshal(e)
		if err != nil {
			log.Printf("[Hub] Publish marshal error (PacienteEstadoEvent): %v", err)
			return nil // fire-and-forget: never propagate serialisation errors
		}
		h.broadcastRole <- roleMessage{Role: model.RoleDoctor, Message: data}
		h.broadcastRole <- roleMessage{Role: model.RoleAdmin, Message: data}

	case model.DoctorEvent:
		data, err := json.Marshal(e)
		if err != nil {
			log.Printf("[Hub] Publish marshal error (DoctorEvent): %v", err)
			return nil
		}
		h.broadcastRole <- roleMessage{Role: model.RoleNurse, Message: data}
		h.broadcastRole <- roleMessage{Role: model.RoleAdmin, Message: data}

	default:
		log.Printf("[Hub] Publish: unrecognised event type %T — dropped", event)
	}
	return nil
}

// ── Targeting helpers ─────────────────────────────────────────────────────────

// SendToUser delivers a payload to a specific connected user by their JWT user_id.
// Silently ignored if the user is not online.
func (h *Hub) SendToUser(userID string, payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[Hub] SendToUser marshal error: %v", err)
		return
	}
	h.mu.RLock()
	client, ok := h.userClients[userID]
	h.mu.RUnlock()
	if ok {
		h.trySend(client, data)
	}
}

// BroadcastToAll sends a payload to every connected client.
func (h *Hub) BroadcastToAll(payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[Hub] BroadcastToAll marshal error: %v", err)
		return
	}
	h.broadcast <- data
}

// ── Lifecycle helpers ─────────────────────────────────────────────────────────

// Register queues a client for addition.
func (h *Hub) Register(client *Client) { h.register <- client }

// Unregister queues a client for removal.
func (h *Hub) Unregister(client *Client) { h.unregister <- client }

// ConnectedCount returns the number of live connections.
func (h *Hub) ConnectedCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// ── Internal ──────────────────────────────────────────────────────────────────

// trySend attempts to enqueue a message on the client's send channel.
// Slow or dead clients are pruned in-place.
func (h *Hub) trySend(client *Client, message []byte) {
	select {
	case client.Send <- message:
	default:
		delete(h.clients, client)
		delete(h.userClients, client.UserID)
		close(client.Send)
	}
}
