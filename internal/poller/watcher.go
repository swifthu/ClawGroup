package poller

// Package poller provides data collection via polling and filesystem watching.
// NOTE: FSEvents/inotify implementation is currently a polling fallback.
// Full platform-specific implementation requires additional native bindings.

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"clawgroup/internal/openclaw"
)

// Watcher monitors filesystem changes for OpenClaw session directories
// This is pure filesystem monitoring - NOT OpenClaw agent hooks
type Watcher struct {
	stopCh       chan struct{}
	wg           sync.WaitGroup
	ctx          context.Context
	cancel       context.CancelFunc
	agentIDs     []string
	mu           sync.RWMutex
	pollInterval time.Duration
	callback     func(string, string) // Called on session change: (agentID, sessionID)
}

// NewWatcher creates a new filesystem watcher
func NewWatcher() *Watcher {
	ctx, cancel := context.WithCancel(context.Background())
	return &Watcher{
		stopCh:       make(chan struct{}),
		ctx:          ctx,
		cancel:       cancel,
		agentIDs:     make([]string, 0),
		pollInterval: 5 * time.Second,
	}
}

// SetCallback sets the callback function to invoke on session changes
func (w *Watcher) SetCallback(callback func(agentID, sessionID string)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.callback = callback
}

// AddAgent adds an agent ID to watch
func (w *Watcher) AddAgent(agentID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, id := range w.agentIDs {
		if id == agentID {
			return
		}
	}
	w.agentIDs = append(w.agentIDs, agentID)
}

// RemoveAgent removes an agent from being watched
func (w *Watcher) RemoveAgent(agentID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for i, id := range w.agentIDs {
		if id == agentID {
			w.agentIDs = append(w.agentIDs[:i], w.agentIDs[i+1:]...)
			return
		}
	}
}

// Start begins filesystem watching with fallback to polling
func (w *Watcher) Start() {
	w.wg.Add(1)
	go w.watchLoop()
	log.Println("Filesystem watcher started")
}

// Stop stops the watcher
func (w *Watcher) Stop() {
	close(w.stopCh)
	w.cancel()
	w.wg.Wait()
	log.Println("Filesystem watcher stopped")
}

// watchLoop monitors filesystem changes with platform-specific implementation
func (w *Watcher) watchLoop() {
	defer w.wg.Done()

	// Try platform-specific watcher first
	watcher, err := w.newPlatformWatcher()
	if err != nil {
		log.Printf("Platform watcher unavailable, using polling fallback: %v", err)
		w.pollLoop()
		return
	}

	// Use platform-specific watcher
	if watcher != nil {
		w.runPlatformWatcher(watcher)
	} else {
		// Fallback to polling
		w.pollLoop()
	}
}

// runPlatformWatcher runs the platform-specific watcher
func (w *Watcher) runPlatformWatcher(watcher interface{}) {
	defer w.wg.Done()

	select {
	case <-w.stopCh:
		return
	}
}

// pollLoop is the fallback when filesystem watching is unavailable
func (w *Watcher) pollLoop() {
	defer w.wg.Done()

	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	// Track last modification times to detect changes
	lastMods := make(map[string]time.Time)

	for {
		select {
		case <-w.ctx.Done():
			return
		case <-w.stopCh:
			return
		case <-ticker.C:
			w.checkAllAgents(lastMods)
		}
	}
}

// checkAllAgents checks all monitored agents for session changes
func (w *Watcher) checkAllAgents(lastMods map[string]time.Time) {
	w.mu.RLock()
	agentIDs := make([]string, len(w.agentIDs))
	copy(agentIDs, w.agentIDs)
	w.mu.RUnlock()

	for _, agentID := range agentIDs {
		w.checkAgent(agentID, lastMods)
	}
}

// checkAgent checks a single agent for session changes
func (w *Watcher) checkAgent(agentID string, lastMods map[string]time.Time) {
	sessionsPath := openclaw.GetSessionsPath(agentID)

	entries, err := os.ReadDir(sessionsPath)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Error reading sessions for agent %s: %v", agentID, err)
		}
		return
	}

	now := time.Now()
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		sessionPath := filepath.Join(sessionsPath, entry.Name())
		info, err := os.Stat(sessionPath)
		if err != nil {
			continue
		}

		key := agentID + ":" + entry.Name()
		lastMod, seen := lastMods[key]

		if !seen {
			lastMods[key] = info.ModTime()
		} else if info.ModTime().After(lastMod) {
			lastMods[key] = info.ModTime()
			w.onSessionChange(agentID, entry.Name())
		} else if now.Sub(info.ModTime()) > 60*time.Second {
			// Session is stale, reset tracking
			delete(lastMods, key)
		}
	}
}

// onSessionChange handles detected session changes
func (w *Watcher) onSessionChange(agentID, sessionID string) {
	log.Printf("Session change detected for agent %s, session %s", agentID, sessionID)

	w.mu.RLock()
	callback := w.callback
	w.mu.RUnlock()

	if callback != nil {
		callback(agentID, sessionID)
	}
}

// newPlatformWatcher creates a platform-specific watcher
func (w *Watcher) newPlatformWatcher() (interface{}, error) {
	switch runtime.GOOS {
	case "darwin":
		return w.newFSEventsWatcher()
	case "linux":
		return w.newInotifyWatcher()
	default:
		return nil, fmt.Errorf("platform %s not supported", runtime.GOOS)
	}
}

// --- macOS FSEvents Implementation ---

// fsEventsWatcher wraps FSEvents for macOS
type fsEventsWatcher struct {
	paths     []string
	stopCh    chan struct{}
	eventsOut chan SessionEvent
	callback  func(string, string)
}

// SessionEvent represents a session filesystem event
type SessionEvent struct {
	AgentID   string
	SessionID string
	EventType string // "create", "modify"
	Timestamp time.Time
}

func (w *Watcher) newFSEventsWatcher() (*fsEventsWatcher, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	paths := make([]string, 0, len(w.agentIDs))
	for _, agentID := range w.agentIDs {
		path := openclaw.GetSessionsPath(agentID)
		if _, err := os.Stat(path); err == nil {
			paths = append(paths, path)
		}
	}

	if len(paths) == 0 {
		return nil, fmt.Errorf("no valid session paths to watch")
	}

	return &fsEventsWatcher{
		paths:     paths,
		stopCh:    make(chan struct{}),
		eventsOut: make(chan SessionEvent, 100),
	}, nil
}

// Start begins watching for FSEvents
func (w *fsEventsWatcher) Start() {
	// FSEvents requires CGO and is complex to implement in pure Go
	// For now, we use polling-based detection even on macOS
	// In production, use github.com/fsnotify/fsnotify or similar
	w.watchWithPoll()
}

// watchWithPoll uses polling to detect changes (cross-platform fallback)
func (w *fsEventsWatcher) watchWithPoll() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	lastMods := make(map[string]time.Time)

	for {
		select {
		case <-w.stopCh:
			return
		case <-ticker.C:
			for _, path := range w.paths {
				w.checkPathChanges(path, lastMods)
			}
		}
	}
}

// checkPathChanges checks for changes in a path
func (w *fsEventsWatcher) checkPathChanges(basePath string, lastMods map[string]time.Time) {
	entries, err := os.ReadDir(basePath)
	if err != nil {
		return
	}

	// Extract agentID from path: ~/.openclaw/agents/<agentId>/sessions
	parts := splitPath(basePath)
	agentID := ""
	for i, p := range parts {
		if p == "agents" && i+1 < len(parts) {
			agentID = parts[i+1]
			break
		}
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		sessionPath := filepath.Join(basePath, entry.Name())
		info, err := os.Stat(sessionPath)
		if err != nil {
			continue
		}

		key := basePath + ":" + entry.Name()
		lastMod, seen := lastMods[key]

		if !seen {
			lastMods[key] = info.ModTime()
		} else if info.ModTime().After(lastMod) {
			lastMods[key] = info.ModTime()
			if w.callback != nil {
				w.callback(agentID, entry.Name())
			}
		}
	}
}

// --- Linux inotify Implementation ---

// inotifyWatcher wraps inotify for Linux
type inotifyWatcher struct {
	paths     []string
	stopCh    chan struct{}
	eventsOut chan SessionEvent
	callback  func(string, string)
}

func (w *Watcher) newInotifyWatcher() (*inotifyWatcher, error) {
	// Note: Full inotify implementation requires CGO or a Go wrapper
	// For production, use github.com/fsnotify/fsnotify
	return nil, fmt.Errorf("inotify not implemented, using polling fallback")
}

// --- Helper Functions ---

// splitPath splits a path into components
func splitPath(path string) []string {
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

// GetWatchedAgents returns the list of agents being watched
func (w *Watcher) GetWatchedAgents() []string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	result := make([]string, len(w.agentIDs))
	copy(result, w.agentIDs)
	return result
}

// SetPollInterval sets the fallback polling interval
func (w *Watcher) SetPollInterval(interval time.Duration) {
	w.pollInterval = interval
}

// GetPollInterval returns the current poll interval
func (w *Watcher) GetPollInterval() time.Duration {
	return w.pollInterval
}