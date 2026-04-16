package types

import "time"

// TaskState represents the state of a task
type TaskState string

const (
	TaskStatePending    TaskState = "pending"
	TaskStateInProgress TaskState = "in_progress"
	TaskStateReview     TaskState = "review"
	TaskStateDone       TaskState = "done"
	TaskStateBlocked    TaskState = "blocked"
)

// AgentStatus represents the status of an agent
type AgentStatus string

const (
	AgentStatusIdle    AgentStatus = "idle"
	AgentStatusBusy    AgentStatus = "busy"
	AgentStatusOffline AgentStatus = "offline"
)

// Task represents a task in the system
type Task struct {
	ID                   string     `json:"id"`
	Description          string     `json:"description"`
	Initiator            string     `json:"initiator"`
	InitiatorType        string     `json:"initiator_type"`
	Assignee             string     `json:"assignee"`
	State                TaskState  `json:"state"`
	VerificationStrategy string     `json:"verification_strategy"`
	CompletionCriteria   string     `json:"completion_criteria"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	Deadline             *time.Time `json:"deadline,omitempty"`
	Priority             string     `json:"priority"`
	ParentTaskID         string     `json:"parent_task_id"`
	RetryCount           int        `json:"retry_count"`
	ErrorMessage         string     `json:"error_message,omitempty"`
	Labels               []string   `json:"labels"`
	EstimatedDuration    string     `json:"estimated_duration"`
	TerminalSummary      string     `json:"terminal_summary,omitempty"`
}

// Agent represents an agent in the system
type Agent struct {
	ID          string      `json:"id"`
	Status      AgentStatus `json:"status"`
	CurrentTask string      `json:"current_task,omitempty"`
	LastActive  time.Time   `json:"last_active"`
}

// DashboardStats represents dashboard statistics
type DashboardStats struct {
	TotalTasks                 int           `json:"total_tasks"`
	ByState                    map[string]int `json:"by_state"`
	Agents                     []Agent       `json:"agents"`
	QueueLength                int           `json:"queue_length"`
	AvgProcessingTimeSeconds   float64       `json:"avg_processing_time_seconds"`
	SuccessRate                float64       `json:"success_rate"`
}

// TaskFilter represents filters for listing tasks
type TaskFilter struct {
	State    string `json:"state,omitempty"`
	Assignee string `json:"assignee,omitempty"`
	Priority string `json:"priority,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Offset   int    `json:"offset,omitempty"`
}

// WSMessage represents a WebSocket message
type WSMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// VerificationStatus represents the status of a verification
type VerificationStatus struct {
	PendingCount int `json:"pending_count"`
	ApprovedCount int `json:"approved_count"`
	RejectedCount int `json:"rejected_count"`
}
