package task

import "time"

type CoordinatedTask struct {
	ID                   string
	Description          string
	Initiator            string
	InitiatorType        string // "human" or "bot"
	Assignee             string
	State                string // pending, in_progress, review, done, blocked
	VerificationStrategy string // "simple" or "criteria"
	CompletionCriteria   string
	CreatedAt            time.Time
	UpdatedAt            time.Time
	Deadline             *time.Time
	Priority             string // "high", "medium", "low"
	ParentTaskID         string
	RetryCount           int
	ErrorMessage         string
	Labels               []string
	EstimatedDuration    string
	TerminalSummary      string
}

type TaskState string

const (
	StatePending    TaskState = "pending"
	StateInProgress TaskState = "in_progress"
	StateReview     TaskState = "review"
	StateDone       TaskState = "done"
	StateBlocked    TaskState = "blocked"
)
