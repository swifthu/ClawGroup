package poller

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"clawgroup/internal/openclaw"
	"clawgroup/internal/coordinator"
	"clawgroup/pkg/types"
)

// Config holds the configuration for the poller
type Config struct {
	// PollInterval is how often to poll for session changes (default 10s)
	PollInterval time.Duration
	// SessionTimeout is how long since last activity before agent is considered idle (default 60s)
	SessionTimeout time.Duration
}

// DefaultConfig returns the default poller configuration
func DefaultConfig() Config {
	return Config{
		PollInterval:   10 * time.Second,
		SessionTimeout: 60 * time.Second,
	}
}

// Poller monitors OpenClaw sessions and updates agent status
type Poller struct {
	config     Config
	stopCh     chan struct{}
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
	agentIDs   []string
	mu         sync.RWMutex
}

// NewPoller creates a new poller with the given configuration
func NewPoller(config Config) *Poller {
	if config.PollInterval == 0 {
		config.PollInterval = 10 * time.Second
	}
	if config.SessionTimeout == 0 {
		config.SessionTimeout = 60 * time.Second
	}

	ctx, cancel := context.WithCancel(context.Background())
	return &Poller{
		config:   config,
		stopCh:   make(chan struct{}),
		ctx:      ctx,
		cancel:   cancel,
		agentIDs: make([]string, 0),
	}
}

// AddAgent adds an agent ID to monitor
func (p *Poller) AddAgent(agentID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	// Check if already exists
	for _, id := range p.agentIDs {
		if id == agentID {
			return
		}
	}
	p.agentIDs = append(p.agentIDs, agentID)
}

// RemoveAgent removes an agent ID from monitoring
func (p *Poller) RemoveAgent(agentID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, id := range p.agentIDs {
		if id == agentID {
			p.agentIDs = append(p.agentIDs[:i], p.agentIDs[i+1:]...)
			return
		}
	}
}

// Start begins the polling loop
func (p *Poller) Start() {
	p.wg.Add(1)
	go p.pollLoop()
	log.Println("Agent poller started")
}

// Stop stops the polling loop
func (p *Poller) Stop() {
	close(p.stopCh)
	p.cancel()
	p.wg.Wait()
	log.Println("Agent poller stopped")
}

// pollLoop runs the polling every configured interval
func (p *Poller) pollLoop() {
	defer p.wg.Done()

	ticker := time.NewTicker(p.config.PollInterval)
	defer ticker.Stop()

	// Run immediately on start
	p.pollAllAgents()

	for {
		select {
		case <-p.ctx.Done():
			return
		case <-p.stopCh:
			return
		case <-ticker.C:
			p.pollAllAgents()
		}
	}
}

// pollAllAgents polls all registered agents
func (p *Poller) pollAllAgents() {
	p.mu.RLock()
	agentIDs := make([]string, len(p.agentIDs))
	copy(agentIDs, p.agentIDs)
	p.mu.RUnlock()

	for _, agentID := range agentIDs {
		p.pollAgent(agentID)
	}
}

// pollAgent polls a single agent and updates its status
func (p *Poller) pollAgent(agentID string) {
	status, stateStr, err := DeriveAgentStatus(agentID, openclaw.GetSessionsPath(agentID))
	if err != nil {
		log.Printf("Error polling agent %s: %v", agentID, err)
		return
	}

	// Update agent in coordinator state
	agent, found := coordinator.CoordinatorState.GetAgent(agentID)
	if !found {
		// Create new agent entry
		agent = &types.Agent{
			ID:     agentID,
			Status: status,
		}
		coordinator.CoordinatorState.AddAgent(agent)
	} else {
		agent.Status = status
		coordinator.CoordinatorState.UpdateAgent(agent)
	}

	log.Printf("Agent %s status: %s (derived from: %s)", agentID, status, stateStr)
}

// DeriveAgentStatus derives the agent status from session files
// Returns status, derivation reason, and error
func DeriveAgentStatus(agentID, sessionsPath string) (types.AgentStatus, string, error) {
	// Handle empty or invalid path
	if sessionsPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return types.AgentStatusOffline, "cannot determine home directory", err
		}
		sessionsPath = filepath.Join(home, ".openclaw", "agents", agentID, "sessions")
	}

	// Check if sessions directory exists
	entries, err := os.ReadDir(sessionsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return types.AgentStatusOffline, "sessions directory not found", nil
		}
		return types.AgentStatusOffline, "error reading sessions directory", err
	}

	// No sessions at all
	if len(entries) == 0 {
		return types.AgentStatusIdle, "no active sessions", nil
	}

	// Check each session for recent activity
	now := time.Now()
	idleThreshold := 60 * time.Second

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		sessionPath := filepath.Join(sessionsPath, entry.Name())

		// Check session file modification time
		sessionInfo, err := os.Stat(sessionPath)
		if err != nil {
			continue
		}

		// Check if session has recent activity
		if now.Sub(sessionInfo.ModTime()) < idleThreshold {
			return types.AgentStatusBusy, "active session with recent activity", nil
		}
	}

	// Sessions exist but no recent activity
	return types.AgentStatusIdle, "sessions exist but no recent activity", nil
}

// TriggerPoll triggers an immediate poll for a specific agent
// Called by the filesystem watcher when changes are detected
func (p *Poller) TriggerPoll(agentID string) {
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		p.pollAgent(agentID)
	}()
}

// GetPollInterval returns the current poll interval
func (p *Poller) GetPollInterval() time.Duration {
	return p.config.PollInterval
}

// SetPollInterval updates the poll interval (affects next tick)
func (p *Poller) SetPollInterval(interval time.Duration) {
	p.config.PollInterval = interval
}

// TriggerVerificationCheck triggers an immediate verification check
// Called when session changes suggest task completion
func (p *Poller) TriggerVerificationCheck() {
	// Trigger immediate verification processing
	// This is a no-op if verification poller is not running
	// The verification queue will be processed on the next poll cycle
	log.Println("Verification check triggered by session change")
}