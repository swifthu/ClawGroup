package openclaw

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
)

// DefaultGatewayPort is the default OpenClaw gateway port
const DefaultGatewayPort = 18789

// Client represents an OpenClaw client connection
type Client struct {
	addr string
}

// NewClient creates a new OpenClaw client
func NewClient() *Client {
	return &Client{
		addr: fmt.Sprintf("localhost:%d", DefaultGatewayPort),
	}
}

// NewClientWithAddr creates a new OpenClaw client with a specific address
func NewClientWithAddr(addr string) *Client {
	return &Client{addr: addr}
}

// Connect establishes a connection to the OpenClaw gateway
func (c *Client) Connect() error {
	conn, err := net.Dial("tcp", c.addr)
	if err != nil {
		return fmt.Errorf("failed to connect to OpenClaw gateway at %s: %w", c.addr, err)
	}
	conn.Close()
	return nil
}

// SessionKeyFormat returns the format string for session keys
// Format: agent:<agentId>:<channel>:<type>:<id>
func SessionKeyFormat(agentID, channel, typ, id string) string {
	return fmt.Sprintf("agent:%s:%s:%s:%s", agentID, channel, typ, id)
}

// GetSessionsPath returns the path to the sessions directory for an agent
func GetSessionsPath(agentID string) string {
	return filepath.Join(os.Getenv("HOME"), ".openclaw", "agents", agentID, "sessions")
}

// sessionsDir returns the sessions directory path for an agent
func sessionsDir(agentID string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".openclaw", "agents", agentID, "sessions")
}

// ListSessions returns a list of session IDs for an agent
func ListSessions(agentID string) ([]string, error) {
	dir := sessionsDir(agentID)
	if dir == "" {
		return nil, fmt.Errorf("cannot determine home directory")
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read sessions directory: %w", err)
	}

	sessions := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			sessions = append(sessions, entry.Name())
		}
	}
	return sessions, nil
}