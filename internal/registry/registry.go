package registry

import "errors"

// ErrAgentNotFound is returned when an agent is not found in the registry.
var ErrAgentNotFound = errors.New("agent not found")

// AgentInfo represents information about a registered agent.
type AgentInfo struct {
	AgentID      string
	Capabilities []string
	Source       string // "manual" or "soul"
}

// Registry defines the interface for agent capability management.
type Registry interface {
	// GetCapabilities returns the capabilities for a given agent.
	GetCapabilities(agentID string) ([]string, error)

	// ListAgents returns all registered agents and their capabilities.
	ListAgents() ([]AgentInfo, error)

	// RegisterManualCapabilities registers or updates capabilities for an agent manually.
	RegisterManualCapabilities(agentID string, caps []string) error
}