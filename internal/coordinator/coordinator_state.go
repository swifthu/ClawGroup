package coordinator

import (
	"database/sql"
	"sync"
	"time"

	"clawgroup/internal/database"
	"clawgroup/pkg/types"
)

// VerificationState persists verification state to the database
type VerificationState struct {
	TaskID            string
	VerificationCount int
	StartedAt         time.Time
	Status            string // "pending_llm", "verified", "failed"
}

// MaxVerificationAttempts is the maximum number of verification attempts before marking as failed
const MaxVerificationAttempts = 3

// MaxConcurrentVerifications is the maximum number of concurrent LLM verifications
const MaxConcurrentVerifications = 3

// inMemoryCoordinatorState holds the in-memory state for the coordinator
type inMemoryCoordinatorState struct {
	mu        sync.RWMutex
	tasks     map[string]*types.Task
	agents    map[string]*types.Agent
	listeners []chan *types.WSMessage
}

// CoordinatorState is the global coordinator state instance
var CoordinatorState *inMemoryCoordinatorState

// NewCoordinatorState creates a new coordinator state
func NewCoordinatorState() *inMemoryCoordinatorState {
	return &inMemoryCoordinatorState{
		tasks:     make(map[string]*types.Task),
		agents:    make(map[string]*types.Agent),
		listeners: make([]chan *types.WSMessage, 0),
	}
}

// InitCoordinatorState initializes the global coordinator state
func InitCoordinatorState() {
	CoordinatorState = NewCoordinatorState()
}

// AddListener adds a WebSocket listener for state changes
func (s *inMemoryCoordinatorState) AddListener(ch chan *types.WSMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.listeners = append(s.listeners, ch)
}

// RemoveListener removes a WebSocket listener
func (s *inMemoryCoordinatorState) RemoveListener(ch chan *types.WSMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, l := range s.listeners {
		if l == ch {
			s.listeners = append(s.listeners[:i], s.listeners[i+1:]...)
			return
		}
	}
}

// NotifyListeners notifies all listeners of a state change
func (s *inMemoryCoordinatorState) NotifyListeners(msg *types.WSMessage) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, l := range s.listeners {
		select {
		case l <- msg:
		default:
			// channel full, skip
		}
	}
}

// GetTask returns a task by ID
func (s *inMemoryCoordinatorState) GetTask(id string) (*types.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	return t, ok
}

// GetAllTasks returns all tasks
func (s *inMemoryCoordinatorState) GetAllTasks() []*types.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks := make([]*types.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		tasks = append(tasks, t)
	}
	return tasks
}

// GetTasksByState returns tasks filtered by state string
func (s *inMemoryCoordinatorState) GetTasksByState(state string) []*types.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks := make([]*types.Task, 0)
	for _, t := range s.tasks {
		if string(t.State) == state {
			tasks = append(tasks, t)
		}
	}
	return tasks
}

// AddTask adds a new task
func (s *inMemoryCoordinatorState) AddTask(t *types.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now()
	}
	if t.UpdatedAt.IsZero() {
		t.UpdatedAt = time.Now()
	}
	s.tasks[t.ID] = t
}

// UpdateTask updates an existing task and notifies listeners
func (s *inMemoryCoordinatorState) UpdateTask(t *types.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.UpdatedAt = time.Now()
	s.tasks[t.ID] = t

	// Notify listeners
	msg := &types.WSMessage{
		Type:    "task_updated",
		Payload: t,
	}
	for _, l := range s.listeners {
		select {
		case l <- msg:
		default:
		}
	}
}

// GetAgent returns an agent by ID
func (s *inMemoryCoordinatorState) GetAgent(id string) (*types.Agent, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.agents[id]
	return a, ok
}

// GetAllAgents returns all agents
func (s *inMemoryCoordinatorState) GetAllAgents() []*types.Agent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	agents := make([]*types.Agent, 0, len(s.agents))
	for _, a := range s.agents {
		agents = append(agents, a)
	}
	return agents
}

// AddAgent adds a new agent
func (s *inMemoryCoordinatorState) AddAgent(a *types.Agent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a.LastActive.IsZero() {
		a.LastActive = time.Now()
	}
	s.agents[a.ID] = a
}

// UpdateAgent updates an existing agent and notifies listeners
func (s *inMemoryCoordinatorState) UpdateAgent(a *types.Agent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a.LastActive = time.Now()
	s.agents[a.ID] = a

	// Notify listeners
	msg := &types.WSMessage{
		Type:    "agent_updated",
		Payload: a,
	}
	for _, l := range s.listeners {
		select {
		case l <- msg:
		default:
		}
	}
}

// GetStats returns dashboard statistics
func (s *inMemoryCoordinatorState) GetStats() *types.DashboardStats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := &types.DashboardStats{
		ByState: make(map[string]int),
		Agents:  make([]types.Agent, 0, len(s.agents)),
	}

	for _, t := range s.tasks {
		stats.TotalTasks++
		stats.ByState[string(t.State)]++
	}

	for _, a := range s.agents {
		stats.Agents = append(stats.Agents, *a)
		if a.Status == types.AgentStatusIdle {
			stats.QueueLength++
		}
	}

	// Calculate average processing time (simplified)
	if stats.TotalTasks > 0 {
		stats.AvgProcessingTimeSeconds = 3600 // placeholder
	}

	// Calculate success rate
	if stats.TotalTasks > 0 {
		done := stats.ByState[string(types.TaskStateDone)]
		stats.SuccessRate = float64(done) / float64(stats.TotalTasks)
	}

	return stats
}

// --- Verification State Persistence Methods ---

const verificationTableSQL = `
CREATE TABLE IF NOT EXISTS coordinator_state (
	task_id TEXT PRIMARY KEY,
	verification_count INTEGER DEFAULT 0,
	started_at TIMESTAMP,
	status TEXT
);`

// InitVerificationStateTable creates the coordinator_state table if it doesn't exist
func InitVerificationStateTable() error {
	if database.DB == nil {
		return nil // Database not initialized, skip
	}
	_, err := database.DB.Exec(verificationTableSQL)
	return err
}

// SaveVerificationState persists a verification state to the database
func SaveVerificationState(vs *VerificationState) error {
	if database.DB == nil {
		return nil // Database not initialized, skip
	}
	_, err := database.DB.Exec(`
		INSERT OR REPLACE INTO coordinator_state (task_id, verification_count, started_at, status)
		VALUES (?, ?, ?, ?)`,
		vs.TaskID, vs.VerificationCount, vs.StartedAt, vs.Status)
	return err
}

// GetVerificationState retrieves a verification state from the database
func GetVerificationState(taskID string) (*VerificationState, error) {
	if database.DB == nil {
		return nil, nil // Database not initialized, skip
	}
	row := database.DB.QueryRow(`
		SELECT task_id, verification_count, started_at, status
		FROM coordinator_state WHERE task_id = ?`, taskID)

	vs := &VerificationState{}
	err := row.Scan(&vs.TaskID, &vs.VerificationCount, &vs.StartedAt, &vs.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return vs, nil
}

// GetPendingVerifications retrieves all pending LLM verifications
func GetPendingVerifications() ([]*VerificationState, error) {
	if database.DB == nil {
		return nil, nil // Database not initialized, skip
	}
	rows, err := database.DB.Query(`
		SELECT task_id, verification_count, started_at, status
		FROM coordinator_state WHERE status = 'pending_llm'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var states []*VerificationState
	for rows.Next() {
		vs := &VerificationState{}
		if err := rows.Scan(&vs.TaskID, &vs.VerificationCount, &vs.StartedAt, &vs.Status); err != nil {
			return nil, err
		}
		states = append(states, vs)
	}
	return states, rows.Err()
}

// DeleteVerificationState removes a verification state from the database
func DeleteVerificationState(taskID string) error {
	if database.DB == nil {
		return nil // Database not initialized, skip
	}
	_, err := database.DB.Exec(`DELETE FROM coordinator_state WHERE task_id = ?`, taskID)
	return err
}

// IncrementVerificationCount increments the verification count for a task
func IncrementVerificationCount(taskID string) error {
	if database.DB == nil {
		return nil // Database not initialized, skip
	}
	_, err := database.DB.Exec(`
		UPDATE coordinator_state SET verification_count = verification_count + 1 WHERE task_id = ?`, taskID)
	return err
}
