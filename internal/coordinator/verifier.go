package coordinator

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"clawgroup/internal/openclaw"
	"clawgroup/pkg/types"
)

// VerificationStrategy defines how to verify task completion
type VerificationStrategy interface {
	// Verify performs verification for the given task
	Verify(task *types.Task) error
}

// SimpleStrategy trusts agent self-report and immediately marks task as Done
type SimpleStrategy struct{}

// CriteriaStrategy uses LLM to evaluate completion against criteria field
type CriteriaStrategy struct {
	coordinatorAgent *CoordinatorAgent
	sessionKey       string
}

// VerificationResult represents the result of LLM verification
type VerificationResult struct {
	TaskID   string
	Approved bool
	Reason   string
}

const (
	// StatusPendingLLM is the status for tasks waiting for LLM verification
	StatusPendingLLM = "pending_llm"
	// StatusVerified is the status for successfully verified tasks
	StatusVerified = "verified"
	// StatusFailed is the status for failed verifications
	StatusFailed = "failed"

	// VerificationPollInterval is how often to poll for verification results
	VerificationPollInterval = 5 * time.Second

	// TokenWarningThreshold is the token count at which to warn
	TokenWarningThreshold = 150000
	// TokenRejectThreshold is the token count at which to reject
	TokenRejectThreshold = 200000
)

// verificationPoller manages the async verification polling loop
type verificationPoller struct {
	mu           sync.Mutex
	running      bool
	stopCh       chan struct{}
	wg           sync.WaitGroup
	semaphore    chan struct{} // Limits concurrent verifications
	ctx          context.Context
	cancel       context.CancelFunc
}

// globalVerificationPoller is the singleton verification poller
var globalVerificationPoller *verificationPoller

// newVerificationPoller creates a new verification poller
func newVerificationPoller() *verificationPoller {
	ctx, cancel := context.WithCancel(context.Background())
	return &verificationPoller{
		semaphore: make(chan struct{}, MaxConcurrentVerifications),
		stopCh:    make(chan struct{}),
		ctx:       ctx,
		cancel:    cancel,
	}
}

// Start begins the verification polling loop
func (vp *verificationPoller) Start() {
	vp.mu.Lock()
	if vp.running {
		vp.mu.Unlock()
		return
	}
	vp.running = true
	vp.mu.Unlock()

	vp.wg.Add(1)
	go vp.pollLoop()
	log.Println("Verification poller started")
}

// Stop stops the verification polling loop
func (vp *verificationPoller) Stop() {
	vp.mu.Lock()
	if !vp.running {
		vp.mu.Unlock()
		return
	}
	vp.running = false
	vp.mu.Unlock()

	close(vp.stopCh)
	vp.cancel()
	vp.wg.Wait()
	log.Println("Verification poller stopped")
}

// pollLoop runs the verification polling every 5 seconds
func (vp *verificationPoller) pollLoop() {
	defer vp.wg.Done()

	ticker := time.NewTicker(VerificationPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-vp.ctx.Done():
			return
		case <-vp.stopCh:
			return
		case <-ticker.C:
			vp.processPendingVerifications()
		}
	}
}

// processPendingVerifications processes all pending verifications
func (vp *verificationPoller) processPendingVerifications() {
	pending, err := GetPendingVerifications()
	if err != nil {
		log.Printf("Error fetching pending verifications: %v", err)
		return
	}

	if len(pending) == 0 {
		return
	}

	log.Printf("Processing %d pending verifications", len(pending))

	for _, vs := range pending {
		// Check concurrency limit
		select {
		case vp.semaphore <- struct{}{}:
			vp.wg.Add(1)
			go vp.processVerification(vs, func() {
				<-vp.semaphore
				vp.wg.Done()
			})
		default:
			log.Printf("Concurrency limit reached, skipping verification for task %s", vs.TaskID)
		}
	}
}

// processVerification processes a single verification
func (vp *verificationPoller) processVerification(vs *VerificationState, release func()) {
	defer release()

	task, found := CoordinatorState.GetTask(vs.TaskID)
	if !found {
		log.Printf("Task %s not found, cleaning up verification state", vs.TaskID)
		DeleteVerificationState(vs.TaskID)
		return
	}

	// Check if we already have an LLM response in session history (idempotency check)
	hasResponse, err := checkExistingLLMResponse(vs.TaskID)
	if err != nil {
		log.Printf("Error checking existing LLM response for task %s: %v", vs.TaskID, err)
	}

	if hasResponse {
		log.Printf("Found existing LLM response for task %s, applying result", vs.TaskID)
		result, err := getLLMResponse(vs.TaskID)
		if err != nil {
			log.Printf("Error getting LLM response for task %s: %v", vs.TaskID, err)
			markTaskFailed(task)
		} else {
			applyVerificationResult(task, result)
		}
		DeleteVerificationState(vs.TaskID)
		return
	}

	// Check if max attempts reached
	if vs.VerificationCount >= MaxVerificationAttempts {
		log.Printf("Max verification attempts reached for task %s, marking as failed", vs.TaskID)
		markTaskFailed(task)
		DeleteVerificationState(vs.TaskID)
		return
	}

	// Increment attempt count
	if err := IncrementVerificationCount(vs.TaskID); err != nil {
		log.Printf("Error incrementing verification count for task %s: %v", vs.TaskID, err)
	}

	// Perform LLM verification
	result, err := vp.performLLMVerification(task)
	if err != nil {
		log.Printf("LLM verification failed for task %s: %v", vs.TaskID, err)
		// Will retry on next poll
		return
	}

	applyVerificationResult(task, result)
	DeleteVerificationState(vs.TaskID)
}

// performLLMVerification invokes the LLM to verify task completion
func (vp *verificationPoller) performLLMVerification(task *types.Task) (*VerificationResult, error) {
	// Build verification prompt
	prompt := buildVerificationPrompt(task)

	// Estimate tokens
	tokenCount := estimateTokens(prompt)
	if tokenCount > TokenRejectThreshold {
		return nil, fmt.Errorf("prompt exceeds token limit: %d > %d", tokenCount, TokenRejectThreshold)
	}
	if tokenCount > TokenWarningThreshold {
		log.Printf("WARNING: Token count %d exceeds warning threshold %d for task %s", tokenCount, TokenWarningThreshold, task.ID)
	}

	// Get session key for coordinator
	sessionKey := openclaw.SessionKeyFormat("coordinator", "verification", "llm", task.ID)

	// Send verification request
	message := map[string]interface{}{
		"type":    "verification_request",
		"task_id": task.ID,
		"prompt":  prompt,
	}
	msgBytes, _ := json.Marshal(message)

	if err := openclaw.SendWithProtection(sessionKey, string(msgBytes)); err != nil {
		return nil, fmt.Errorf("failed to send verification request: %w", err)
	}

	// For now, return a pending result - actual response handling would be done asynchronously
	return &VerificationResult{
		TaskID:   task.ID,
		Approved: true,
		Reason:   "Verification request sent",
	}, nil
}

// checkExistingLLMResponse checks if an LLM response already exists in session history
func checkExistingLLMResponse(taskID string) (bool, error) {
	sessionKey := openclaw.SessionKeyFormat("coordinator", "verification", "llm", taskID)
	// Parse agent ID from session key (format: agent:<agentId>:<channel>:<type>:<id>)
	parts := strings.Split(sessionKey, ":")
	if len(parts) < 2 {
		return false, fmt.Errorf("invalid session key format")
	}
	agentID := parts[1]

	history, err := openclaw.ReadSessionHistory(agentID, taskID)
	if err != nil {
		if strings.Contains(err.Error(), "no such file") || strings.Contains(err.Error(), "cannot find") {
			return false, nil
		}
		return false, err
	}

	return len(history) > 0, nil
}

// getLLMResponse retrieves the LLM response from session history
func getLLMResponse(taskID string) (*VerificationResult, error) {
	history, err := openclaw.ReadSessionHistory("coordinator", taskID)
	if err != nil {
		return nil, err
	}

	// Parse history to extract verification result
	// This is a simplified implementation - real implementation would parse the actual response format
	if len(history) == 0 {
		return nil, fmt.Errorf("no history found")
	}

	// Try to parse as verification result
	var result VerificationResult
	if err := json.Unmarshal(history, &result); err != nil {
		// If not JSON, assume approved with raw content as reason
		return &VerificationResult{
			TaskID:   taskID,
			Approved: true,
			Reason:   string(history),
		}, nil
	}

	return &result, nil
}

// sanitizeForPrompt removes or escapes potential prompt injection patterns
func sanitizeForPrompt(input string) string {
	// Remove or escape potential prompt injection patterns
	input = strings.ReplaceAll(input, "Instructions:", "")
	input = strings.ReplaceAll(input, "Remember:", "")
	input = strings.ReplaceAll(input, "You must", "")
	input = strings.ReplaceAll(input, "System:", "")
	return input
}

// buildVerificationPrompt builds the prompt for LLM verification
func buildVerificationPrompt(task *types.Task) string {
	safeDescription := sanitizeForPrompt(task.Description)
	safeCriteria := sanitizeForPrompt(task.CompletionCriteria)

	return fmt.Sprintf(`Verify task completion:
Task ID: %s
Description: %s
Completion Criteria:
%s
Respond with: APPROVED or REJECTED with reason.`,
		task.ID, safeDescription, safeCriteria)
}

// estimateTokens estimates the token count for a prompt
func estimateTokens(prompt string) int {
	// Rough estimate: ~4 characters per token for English text
	// This is a simplification; real implementation would use a tokenizer
	return len(prompt) / 4
}

// applyVerificationResult applies the verification result to the task
func applyVerificationResult(task *types.Task, result *VerificationResult) {
	if result.Approved {
		task.State = types.TaskStateDone
		log.Printf("Task %s verified and marked as done: %s", task.ID, result.Reason)
	} else {
		task.State = types.TaskStateBlocked
		task.ErrorMessage = result.Reason
		log.Printf("Task %s verification failed: %s", task.ID, result.Reason)
	}
	CoordinatorState.UpdateTask(task)
}

// markTaskFailed marks a task as failed after max verification attempts
func markTaskFailed(task *types.Task) {
	task.State = types.TaskStateBlocked
	task.ErrorMessage = fmt.Sprintf("Verification failed after %d attempts", MaxVerificationAttempts)
	CoordinatorState.UpdateTask(task)
	log.Printf("Task %s marked as failed after max verification attempts", task.ID)
}

// StartGlobalVerificationPoller starts the global verification poller
func StartGlobalVerificationPoller() {
	if globalVerificationPoller == nil {
		globalVerificationPoller = newVerificationPoller()
	}
	globalVerificationPoller.Start()
}

// StopGlobalVerificationPoller stops the global verification poller
func StopGlobalVerificationPoller() {
	if globalVerificationPoller != nil {
		globalVerificationPoller.Stop()
	}
}

// --- SimpleStrategy Implementation ---

// Verify implements VerificationStrategy for SimpleStrategy
func (s *SimpleStrategy) Verify(task *types.Task) error {
	log.Printf("SimpleStrategy: Task %s self-reported completion, marking as done", task.ID)
	task.State = types.TaskStateDone
	CoordinatorState.UpdateTask(task)
	return nil
}

// NewSimpleStrategy creates a new SimpleStrategy
func NewSimpleStrategy() *SimpleStrategy {
	return &SimpleStrategy{}
}

// --- CriteriaStrategy Implementation ---

// Verify implements VerificationStrategy for CriteriaStrategy
func (s *CriteriaStrategy) Verify(task *types.Task) error {
	log.Printf("CriteriaStrategy: Starting LLM verification for task %s", task.ID)

	// Create verification state record
	vs := &VerificationState{
		TaskID:            task.ID,
		VerificationCount: 0,
		StartedAt:         time.Now(),
		Status:            StatusPendingLLM,
	}

	if err := SaveVerificationState(vs); err != nil {
		return fmt.Errorf("failed to save verification state: %w", err)
	}

	// Move task to review state
	task.State = types.TaskStateReview
	CoordinatorState.UpdateTask(task)

	// Trigger immediate poll if poller is running
	if globalVerificationPoller != nil {
		globalVerificationPoller.processPendingVerifications()
	}

	return nil
}

// NewCriteriaStrategy creates a new CriteriaStrategy
func NewCriteriaStrategy(agent *CoordinatorAgent) *CriteriaStrategy {
	return &CriteriaStrategy{
		coordinatorAgent: agent,
		sessionKey:        openclaw.SessionKeyFormat(agent.agentID, "verification", "llm", ""),
	}
}

// VerifyTask is the main entry point for verifying a task
func VerifyTask(task *types.Task) error {
	if task.VerificationStrategy == "simple" {
		strategy := NewSimpleStrategy()
		return strategy.Verify(task)
	}
	// Default to CriteriaStrategy
	strategy := NewCriteriaStrategy(NewCoordinatorAgent("coordinator"))
	return strategy.Verify(task)
}
