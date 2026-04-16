package dashboard

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"

	"clawgroup/internal/coordinator"
	"clawgroup/pkg/types"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		allowedOrigins := map[string]bool{
			"http://localhost:8080": true,
			"http://localhost:3000": true,
		}
		origin := r.Header.Get("Origin")
		return allowedOrigins[origin]
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

// Server represents the dashboard HTTP server
type Server struct {
	router *mux.Router
	server *http.Server
}

// NewServer creates a new dashboard server
func NewServer(addr string) *Server {
	router := mux.NewRouter()
	server := &Server{
		router: router,
		server: &http.Server{
			Addr:         addr,
			Handler:      router,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}

	server.setupRoutes()
	return server
}

// setupRoutes configures all HTTP and WebSocket routes
func (s *Server) setupRoutes() {
	api := s.router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/tasks", ListTasks).Methods("GET")
	api.HandleFunc("/tasks/{id}", GetTask).Methods("GET")
	api.HandleFunc("/stats", GetStats).Methods("GET")
	api.HandleFunc("/agents", GetAgents).Methods("GET")
	api.HandleFunc("/verification-status", GetVerificationStatus).Methods("GET")

	s.router.HandleFunc("/ws", handleWebSocket)
	s.router.HandleFunc("/", handleIndex)
}

// Start starts the dashboard server
func (s *Server) Start() error {
	log.Printf("Dashboard server starting on %s", s.server.Addr)
	return s.server.ListenAndServe()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() error {
	log.Println("Dashboard server shutting down")
	return s.server.Close()
}

// handleIndex serves the main dashboard page
func handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "internal/dashboard/templates/index.html")
}

// handleWebSocket handles WebSocket connections for real-time updates
func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	ch := make(chan *types.WSMessage, 100)
	coordinator.CoordinatorState.AddListener(ch)
	defer coordinator.CoordinatorState.RemoveListener(ch)

	stats := coordinator.CoordinatorState.GetStats()
	initialMsg := &types.WSMessage{Type: "initial", Payload: stats}
	if err := conn.WriteJSON(initialMsg); err != nil {
		log.Printf("Error sending initial message: %v", err)
		return
	}

	go func() {
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	}()

	go func() {
		for msg := range ch {
			if err := conn.WriteJSON(msg); err != nil {
				log.Printf("Error sending WebSocket message: %v", err)
				return
			}
		}
	}()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case msg := <-ch:
			if err := conn.WriteJSON(msg); err != nil {
				return
			}
		case <-ticker.C:
			if err := conn.WriteJSON(&types.WSMessage{Type: "ping", Payload: nil}); err != nil {
				return
			}
		}
	}
}

// BroadcastUpdate broadcasts a state update to all WebSocket clients
func BroadcastUpdate(updateType string, payload interface{}) {
	msg := &types.WSMessage{Type: updateType, Payload: payload}
	coordinator.CoordinatorState.NotifyListeners(msg)
}
