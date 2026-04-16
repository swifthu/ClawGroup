package coordinator

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"clawgroup/internal/openclaw"
	"clawgroup/pkg/types"
)

// ToolDefinition represents a tool definition for the coordinator
type ToolDefinition struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	InputSchema any    `json:"input_schema"`
}

// CoordinatorAgent represents the OpenClaw-enabled coordinator agent
type CoordinatorAgent struct {
	agentID        string
	openclawClient *openclaw.Client
	dispatcher     *Dispatcher
	tools          []ToolDefinition
}

// NewCoordinatorAgent creates a new coordinator agent
func NewCoordinatorAgent(agentID string) *CoordinatorAgent {
	return &CoordinatorAgent{
		agentID:        agentID,
		openclawClient: openclaw.NewClient(),
		dispatcher:     NewDispatcher(),
		tools:          loadToolDefinitions(),
	}
}

// loadToolDefinitions loads the tool definitions for the coordinator
func loadToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "sessions_send",
			Description: "Send a message to an agent session",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"session_key": map[string]any{"type": "string"},
					"message":     map[string]any{"type": "string"},
				},
				"required": []string{"session_key", "message"},
			},
		},
		{
			Name:        "sessions_list",
			Description: "List active sessions for an agent",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"agent_id": map[string]any{"type": "string"},
				},
				"required": []string{"agent_id"},
			},
		},
		{
			Name:        "sessions_history",
			Description: "Get session history for an agent",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"session_id": map[string]any{"type": "string"},
				},
				"required": []string{"session_id"},
			},
		},
	}
}

// Register registers the coordinator as an OpenClaw agent
func (a *CoordinatorAgent) Register() error {
	log.Printf("Registering CoordinatorAgent with OpenClaw, agent_id=%s", a.agentID)

	// Verify connection to OpenClaw gateway
	if err := a.openclawClient.Connect(); err != nil {
		return fmt.Errorf("failed to connect to OpenClaw gateway: %w", err)
	}

	// Register agent capabilities (in a real implementation, this would call OpenClaw API)
	log.Printf("CoordinatorAgent registered successfully")
	return nil
}

// GetTools returns the tool definitions for the coordinator
func (a *CoordinatorAgent) GetTools() []ToolDefinition {
	return a.tools
}

// ListActiveSessions lists active sessions for all registered agents
func (a *CoordinatorAgent) ListActiveSessions() ([]string, error) {
	// In a real implementation, this would query OpenClaw for active sessions
	// For now, we return sessions from the coordinator's own sessions directory
	return openclaw.ListSessions(a.agentID)
}

// SendTaskToAgent sends a task to a specific agent
func (a *CoordinatorAgent) SendTaskToAgent(task *types.Task, targetAgentID string) error {
	// Update task assignee
	task.Assignee = targetAgentID

	// Dispatch via the dispatcher
	return a.dispatcher.DispatchTask(task)
}

// HandleTaskCommand handles task management commands
func (a *CoordinatorAgent) HandleTaskCommand(command string, args map[string]any) (string, error) {
	switch command {
	case "dispatch":
		taskID, ok := args["task_id"].(string)
		if !ok {
			return "", fmt.Errorf("missing or invalid task_id")
		}
		task, found := CoordinatorState.GetTask(taskID)
		if !found {
			return "", fmt.Errorf("task not found: %s", taskID)
		}
		if err := a.dispatcher.DispatchTask(task); err != nil {
			return "", fmt.Errorf("failed to dispatch task: %w", err)
		}
		return fmt.Sprintf("Task %s dispatched successfully", taskID), nil

	case "list_sessions":
		sessions, err := a.ListActiveSessions()
		if err != nil {
			return "", fmt.Errorf("failed to list sessions: %w", err)
		}
		data, _ := json.Marshal(sessions)
		return string(data), nil

	case "delegate":
		taskID, ok := args["task_id"].(string)
		if !ok {
			return "", fmt.Errorf("missing or invalid task_id")
		}
		chain, ok := args["delegation_chain"].([]any)
		if !ok {
			return "", fmt.Errorf("missing or invalid delegation_chain")
		}
		chainStr := make([]string, len(chain))
		for i, v := range chain {
			chainStr[i] = fmt.Sprintf("%v", v)
		}
		task, found := CoordinatorState.GetTask(taskID)
		if !found {
			return "", fmt.Errorf("task not found: %s", taskID)
		}
		if err := a.dispatcher.HandleDelegationChain(task, chainStr); err != nil {
			return "", fmt.Errorf("failed to delegate task: %w", err)
		}
		return fmt.Sprintf("Task %s delegated through chain: %v", taskID, chainStr), nil

	default:
		return "", fmt.Errorf("unknown command: %s", command)
	}
}

// Start starts the coordinator agent
func (a *CoordinatorAgent) Start() error {
	if err := a.Register(); err != nil {
		return err
	}

	log.Printf("CoordinatorAgent started, agent_id=%s, time=%v", a.agentID, time.Now())
	return nil
}
