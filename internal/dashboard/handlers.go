package dashboard

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"clawgroup/internal/coordinator"
	"clawgroup/pkg/types"
)

// ListTasks handles GET /api/tasks
func ListTasks(w http.ResponseWriter, r *http.Request) {
	state := r.URL.Query().Get("state")
	assignee := r.URL.Query().Get("assignee")
	priority := r.URL.Query().Get("priority")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	tasks := coordinator.CoordinatorState.GetAllTasks()

	filtered := make([]*types.Task, 0)
	for _, t := range tasks {
		if state != "" && string(t.State) != state {
			continue
		}
		if assignee != "" && t.Assignee != assignee {
			continue
		}
		if priority != "" && t.Priority != priority {
			continue
		}
		filtered = append(filtered, t)
	}

	if offsetStr != "" || limitStr != "" {
		off, _ := strconv.Atoi(offsetStr)
		lim, _ := strconv.Atoi(limitStr)
		if off < len(filtered) {
			filtered = filtered[off:]
		}
		if lim > 0 && lim < len(filtered) {
			filtered = filtered[:lim]
		}
	}

	WriteJSON(w, filtered)
}

// GetTask handles GET /api/tasks/:id
func GetTask(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	task, ok := coordinator.CoordinatorState.GetTask(id)
	if !ok {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	WriteJSON(w, task)
}

// GetStats handles GET /api/stats
func GetStats(w http.ResponseWriter, r *http.Request) {
	stats := coordinator.CoordinatorState.GetStats()
	WriteJSON(w, stats)
}

// GetAgents handles GET /api/agents
func GetAgents(w http.ResponseWriter, r *http.Request) {
	agents := coordinator.CoordinatorState.GetAllAgents()
	WriteJSON(w, agents)
}

// GetVerificationStatus handles GET /api/verification-status
func GetVerificationStatus(w http.ResponseWriter, r *http.Request) {
	tasks := coordinator.CoordinatorState.GetTasksByState("review")

	status := &types.VerificationStatus{
		PendingCount:  len(tasks),
		ApprovedCount: 0,
		RejectedCount: 0,
	}

	WriteJSON(w, status)
}

// WriteJSON writes JSON response
func WriteJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON: %v", err)
	}
}
