package coordinator

import (
	"fmt"
	"log"

	"clawgroup/internal/openclaw"
	"clawgroup/pkg/types"
)

// Dispatcher handles task dispatching to agents via OpenClaw
type Dispatcher struct {
	openclawClient *openclaw.Client
}

// NewDispatcher creates a new task dispatcher
func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		openclawClient: openclaw.NewClient(),
	}
}

// DispatchTask sends a task to the assigned agent
func (d *Dispatcher) DispatchTask(task *types.Task) error {
	// Check token limit before sending
	tokens := openclaw.EstimateTokens(task.Description)
	if tokens > openclaw.MaxTokens {
		return fmt.Errorf("task description exceeds token limit: %d tokens", tokens)
	}
	if tokens > openclaw.WarningTokens {
		log.Printf("Warning: Task description approaching token limit: task_id=%s, tokens=%d", task.ID, tokens)
	}

	// Build session key for the assignee
	sessionKey := openclaw.SessionKeyFormat(task.Assignee, "tasks", "dispatch", task.ID)

	// Send task to assignee via sessions_send
	message := formatTaskMessage(task)
	return openclaw.SendWithProtection(sessionKey, message)
}

// formatTaskMessage formats a task as a message for the agent
func formatTaskMessage(task *types.Task) string {
	return fmt.Sprintf("Task: %s\nDescription: %s\nPriority: %s\nID: %s",
		task.ID, task.Description, task.Priority, task.ID)
}

// TrackStateTransition tracks task state transitions
func (d *Dispatcher) TrackStateTransition(taskID string, fromState, toState string) {
	log.Printf("Task state transition: task_id=%s, from=%s, to=%s", taskID, fromState, toState)
}

// HandleDelegationChain handles delegation of tasks through a chain of agents
func (d *Dispatcher) HandleDelegationChain(task *types.Task, delegationChain []string) error {
	if len(delegationChain) == 0 {
		return d.DispatchTask(task)
	}

	currentAssignee := delegationChain[0]
	task.Assignee = currentAssignee

	sessionKey := openclaw.SessionKeyFormat(currentAssignee, "delegation", "chain", task.ID)
	delegationInfo := fmt.Sprintf("Delegation chain: %v", delegationChain)
	message := formatTaskMessage(task) + "\n" + delegationInfo

	return openclaw.SendWithProtection(sessionKey, message)
}