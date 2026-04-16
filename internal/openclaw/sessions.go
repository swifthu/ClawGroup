package openclaw

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// sessions_send sends a message to a session
// In a real implementation, this would communicate with the OpenClaw gateway
func sessions_send(sessionKey, message string) error {
	log.Printf("sessions_send: key=%s, msg_len=%d", sessionKey, len(message))
	// TODO: Implement actual OpenClaw gateway communication
	// For now, this is a stub that logs the message
	return nil
}

// sessions_list returns a list of active sessions for an agent
func sessions_list(agentID string) ([]string, error) {
	log.Printf("sessions_list: agent_id=%s", agentID)
	return ListSessions(agentID)
}

// sessions_history returns the history for a session
func sessions_history(sessionID string) ([]string, error) {
	log.Printf("sessions_history: session_id=%s", sessionID)
	// TODO: Read session history from ~/.openclaw/agents/<agentId>/sessions/<sessionId>/
	return nil, nil
}

// ReadSessionHistory reads the history file for a session
func ReadSessionHistory(agentID, sessionID string) ([]byte, error) {
	dir := sessionsDir(agentID)
	if dir == "" {
		return nil, fmt.Errorf("cannot determine home directory")
	}
	historyPath := filepath.Join(dir, sessionID, "history")
	return os.ReadFile(historyPath)
}