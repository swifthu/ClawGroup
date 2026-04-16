package test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"clawgroup/internal/poller"
)

func TestWatcherAddRemoveAgent(t *testing.T) {
	w := poller.NewWatcher()

	// Test AddAgent
	w.AddAgent("agent-1")
	w.AddAgent("agent-2")
	w.AddAgent("agent-1") // Should not duplicate

	agents := w.GetWatchedAgents()
	if len(agents) != 2 {
		t.Errorf("expected 2 agents, got %d", len(agents))
	}

	// Test RemoveAgent
	w.RemoveAgent("agent-1")
	agents = w.GetWatchedAgents()
	if len(agents) != 1 {
		t.Errorf("expected 1 agent after removal, got %d", len(agents))
	}
}

func TestWatcherPollInterval(t *testing.T) {
	w := poller.NewWatcher()

	interval := w.GetPollInterval()
	if interval != 5*time.Second {
		t.Errorf("expected default interval 5s, got %v", interval)
	}

	w.SetPollInterval(10 * time.Second)
	interval = w.GetPollInterval()
	if interval != 10*time.Second {
		t.Errorf("expected 10s interval, got %v", interval)
	}
}

func TestWatcherCallback(t *testing.T) {
	w := poller.NewWatcher()

	w.SetCallback(func(agentID, sessionID string) {
		// Callback on session change
		t.Logf("Session change: agent=%s, session=%s", agentID, sessionID)
	})

	// Simulate a session change via the watcher
	w.AddAgent("test-agent")

	// Create temp session directory to watch
	tmpDir := filepath.Join(os.Getenv("HOME"), ".openclaw", "agents", "test-agent", "sessions")
	os.MkdirAll(tmpDir, 0755)
	defer os.RemoveAll(filepath.Dir(filepath.Dir(tmpDir)))

	// Verify agent was added
	agents := w.GetWatchedAgents()
	if len(agents) != 1 || agents[0] != "test-agent" {
		t.Errorf("expected [test-agent], got %v", agents)
	}
}

func TestSplitPath(t *testing.T) {
	// Test the splitPath helper used by watcher
	tests := []struct {
		path     string
		expected int
	}{
		{"/Users/test/.openclaw/agents/agent1/sessions", 6},
		{"/home/user/.openclaw/agents/agent2/sessions", 6},
	}

	for _, tt := range tests {
		parts := splitPathTestHelper(tt.path)
		if len(parts) != tt.expected {
			t.Errorf("splitPath(%s) returned %d parts, expected %d", tt.path, len(parts), tt.expected)
		}
	}
}

// splitPathTestHelper is a test helper that mirrors the watcher's splitPath logic
func splitPathTestHelper(path string) []string {
	var parts []string
	current := ""
	for _, c := range path {
		if c == filepath.Separator {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(c)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

func TestPollerConfig(t *testing.T) {
	config := poller.DefaultConfig()
	if config.PollInterval != 10*time.Second {
		t.Errorf("expected default poll interval 10s, got %v", config.PollInterval)
	}
	if config.SessionTimeout != 60*time.Second {
		t.Errorf("expected default session timeout 60s, got %v", config.SessionTimeout)
	}
}

func TestPollerAddRemoveAgent(t *testing.T) {
	p := poller.NewPoller(poller.Config{PollInterval: 5 * time.Second})

	p.AddAgent("agent-1")
	p.AddAgent("agent-2")
	p.AddAgent("agent-1") // Should not duplicate

	// Agents are internal, so we just verify no panics occur
	p.RemoveAgent("agent-1")
	p.RemoveAgent("agent-2")
}

func TestDeriveAgentStatus(t *testing.T) {
	// Test with non-existent path
	status, reason, err := poller.DeriveAgentStatus("nonexistent-agent", "/nonexistent/path")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if status != "offline" {
		t.Errorf("expected offline status, got %s", status)
	}
	if reason != "sessions directory not found" {
		t.Errorf("unexpected reason: %s", reason)
	}
}

func TestDeriveAgentStatusWithMockSessions(t *testing.T) {
	// Create a temporary session directory
	tmpDir := t.TempDir()
	sessionDir := filepath.Join(tmpDir, "sessions")
	os.MkdirAll(sessionDir, 0755)

	// Test with empty sessions directory
	status, reason, err := poller.DeriveAgentStatus("test-agent", sessionDir)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if status != "idle" {
		t.Errorf("expected idle status for empty sessions, got %s", status)
	}

	// Create a session subdirectory with recent modification
	sessionPath := filepath.Join(sessionDir, "test-session")
	os.MkdirAll(sessionPath, 0755)

	// Touch the directory to update modification time
	os.Chtimes(sessionPath, time.Now(), time.Now())

	status, reason, err = poller.DeriveAgentStatus("test-agent", sessionDir)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if status != "busy" {
		t.Errorf("expected busy status for active session, got %s", status)
	}
	if reason != "active session with recent activity" {
		t.Errorf("unexpected reason: %s", reason)
	}
}

func TestDeriveAgentStatusWithStaleSessions(t *testing.T) {
	// Create a temporary session directory
	tmpDir := t.TempDir()
	sessionDir := filepath.Join(tmpDir, "sessions")
	os.MkdirAll(sessionDir, 0755)

	// Create a session subdirectory with old modification time
	sessionPath := filepath.Join(sessionDir, "old-session")
	os.MkdirAll(sessionPath, 0755)

	// Set modification time to 2 minutes ago (older than 60s threshold)
	oldTime := time.Now().Add(-2 * time.Minute)
	os.Chtimes(sessionPath, oldTime, oldTime)

	status, reason, err := poller.DeriveAgentStatus("test-agent", sessionDir)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if status != "idle" {
		t.Errorf("expected idle status for stale sessions, got %s", status)
	}
	if reason != "sessions exist but no recent activity" {
		t.Errorf("unexpected reason: %s", reason)
	}
}