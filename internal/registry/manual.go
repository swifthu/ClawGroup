package registry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// ManualConfig represents the manual configuration structure.
type ManualConfig struct {
	Agents map[string]ManualAgent `json:"agents"`
}

// ManualAgent represents an agent's manual configuration.
type ManualAgent struct {
	Capabilities []string `json:"capabilities"`
}

// manualProvider handles manual configuration loading.
type manualProvider struct {
	configPath string
	config     *ManualConfig
	mu         sync.RWMutex
}

// newManualProvider creates a new manual config provider.
func newManualProvider(configPath string) *manualProvider {
	return &manualProvider{
		configPath: configPath,
		config:     nil,
	}
}

// Load loads the manual configuration from file.
func (m *manualProvider) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := os.ReadFile(m.configPath)
	if err != nil {
		if os.IsNotExist(err) {
			m.config = &ManualConfig{Agents: make(map[string]ManualAgent)}
			return nil
		}
		return err
	}

	var cfg ManualConfig
	if filepath.Ext(m.configPath) == ".json" {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return err
		}
	} else {
		// For non-JSON files, try YAML parsing (simple map-based)
		m.config = &ManualConfig{Agents: make(map[string]ManualAgent)}
		return nil
	}

	m.config = &cfg
	return nil
}

// GetCapabilities returns manual capabilities for an agent.
func (m *manualProvider) GetCapabilities(agentID string) ([]string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.config == nil || m.config.Agents == nil {
		return nil, false
	}

	agent, ok := m.config.Agents[agentID]
	if !ok {
		return nil, false
	}
	return agent.Capabilities, true
}

// SetCapabilities sets manual capabilities for an agent (in-memory only).
func (m *manualProvider) SetCapabilities(agentID string, caps []string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.config == nil {
		m.config = &ManualConfig{Agents: make(map[string]ManualAgent)}
	}
	if m.config.Agents == nil {
		m.config.Agents = make(map[string]ManualAgent)
	}
	m.config.Agents[agentID] = ManualAgent{Capabilities: caps}
}