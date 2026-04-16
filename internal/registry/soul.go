package registry

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// DefaultCapabilities are fallback capabilities when no SOUL.md is found.
var DefaultCapabilities = []string{"general-purpose"}

// soulProvider handles SOUL.md auto-discovery.
type soulProvider struct {
	agentsDir string
	cache     map[string][]string
}

// newSoulProvider creates a new SOUL.md auto-discovery provider.
func newSoulProvider(agentsDir string) *soulProvider {
	return &soulProvider{
		agentsDir: agentsDir,
		cache:     make(map[string][]string),
	}
}

// ParseSOULMD parses a SOUL.md file and extracts capabilities.
func ParseSOULMD(content string) []string {
	var capabilities []string
	inCapabilities := false
	scanner := bufio.NewScanner(strings.NewReader(content))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Check for ## Capabilities section
		if line == "## Capabilities" || line == "## Capabilities" {
			inCapabilities = true
			continue
		}

		// Check for other ## sections (end of Capabilities)
		if strings.HasPrefix(line, "## ") && line != "## Capabilities" {
			inCapabilities = false
			continue
		}

		// Extract capability lines within Capabilities section
		if inCapabilities && strings.HasPrefix(line, "- skill:") {
			cap := strings.TrimPrefix(line, "- skill:")
			cap = strings.TrimSpace(cap)
			if cap != "" {
				capabilities = append(capabilities, cap)
			}
		}
	}

	// Return default capabilities if nothing found
	if len(capabilities) == 0 {
		return DefaultCapabilities
	}
	return capabilities
}

// GetCapabilities returns capabilities from SOUL.md for an agent.
func (s *soulProvider) GetCapabilities(agentID string) ([]string, error) {
	// Check cache first
	if caps, ok := s.cache[agentID]; ok {
		return caps, nil
	}

	soulPath := filepath.Join(s.agentsDir, agentID, "SOUL.md")
	data, err := os.ReadFile(soulPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Try default capabilities
			s.cache[agentID] = DefaultCapabilities
			return DefaultCapabilities, nil
		}
		return nil, err
	}

	caps := ParseSOULMD(string(data))
	s.cache[agentID] = caps
	return caps, nil
}