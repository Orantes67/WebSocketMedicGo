package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"vitallink/src/infrastructure/auth"
	ws "vitallink/src/infrastructure/websocket"
	"vitallink/src/presentation/handler"
)

func main() {
	// Load .env (silently ignored if absent — use real env vars in production)
	if err := godotenv.Load(); err != nil {
		log.Println("[main] No .env file found, using environment variables")
	}

	port           := getEnv("PORT", "8080")
	externalAPIURL := getEnv("EXTERNAL_API_URL", "https://medicgo.sbs")

	// ── Infrastructure ───────────────────────────────────────────────────────
	// Hub is the implementation of EventPublisher that the external API injects.
	// When the API calls hub.Publish(event), the hub routes the event to the
	// correct WebSocket clients by role.
	hub := ws.NewHub()
	go hub.Run()

	// ── Presentation ─────────────────────────────────────────────────────────
	authProxy  := auth.NewAuthProxy(externalAPIURL)
	authHandler := handler.NewAuthHandler(authProxy)
	wsHandler  := handler.NewWebSocketHandler(hub)

	// ── Router ───────────────────────────────────────────────────────────────
	mux := http.NewServeMux()

	// Auth — proxied to the external MedicGo API (no JWT required)
	mux.HandleFunc("/api/auth/login",    authHandler.Login)
	mux.HandleFunc("/api/auth/register", authHandler.Register)

	// WebSocket — JWT required (header OR ?token= query param)
	mux.Handle("/ws",
		auth.JWTMiddleware(http.HandlerFunc(wsHandler.ServeWS)))

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","connected_clients":` +
			itoa(hub.ConnectedCount()) + `}`))
	})

	log.Printf("🏥  VitalLink WebSocket Server")
	log.Printf("     Port         : %s", port)
	log.Printf("     External API : %s", externalAPIURL)
	log.Printf("     Health       : http://localhost:%s/health", port)
	log.Printf("     WebSocket    : ws://localhost:%s/ws?token=<JWT>", port)
	log.Printf("     Auth login   : POST http://localhost:%s/api/auth/login", port)
	log.Printf("     Auth register: POST http://localhost:%s/api/auth/register", port)

	if err := http.ListenAndServe(":"+port, corsMiddleware(mux)); err != nil {
		log.Fatalf("[main] Server error: %v", err)
	}
}

// corsMiddleware adds CORS headers.
// Restrict ALLOWED_ORIGINS in production.
func corsMiddleware(next http.Handler) http.Handler {
	allowedOrigins := getEnv("ALLOWED_ORIGINS", "*")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigins)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
