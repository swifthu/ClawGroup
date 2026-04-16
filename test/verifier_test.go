package test

import (
	"testing"
	"time"

	"clawgroup/internal/coordinator"
	"clawgroup/pkg/types"
)

func TestSimpleStrategy(t *testing.T) {
	// Initialize coordinator state
	coordinator.InitCoordinatorState()

	// Create a test task
	task := &types.Task{
		ID:                   "test-task-1",
		Description:          "Test task for simple strategy",
		State:                types.TaskStateReview,
		VerificationStrategy: "simple",
		CreatedAt:            time.Now(),
	}

	// Add task to coordinator state
	coordinator.CoordinatorState.AddTask(task)

	// Create and apply simple strategy
	strategy := coordinator.NewSimpleStrategy()
	if err := strategy.Verify(task); err != nil {
		t.Fatalf("SimpleStrategy.Verify failed: %v", err)
	}

	// Verify task is marked as done
	if task.State != types.TaskStateDone {
		t.Errorf("Expected task state to be 'done', got '%s'", task.State)
	}
}

func TestCriteriaStrategy(t *testing.T) {
	// Initialize coordinator state
	coordinator.InitCoordinatorState()

	// Create a test task
	task := &types.Task{
		ID:                   "test-task-2",
		Description:          "Test task for criteria strategy",
		State:                types.TaskStateReview,
		VerificationStrategy: "criteria",
		CompletionCriteria:   "Task must complete successfully",
		CreatedAt:            time.Now(),
	}

	// Add task to coordinator state
	coordinator.CoordinatorState.AddTask(task)

	// Verify task starts in review state
	if task.State != types.TaskStateReview {
		t.Errorf("Expected initial task state to be 'review', got '%s'", task.State)
	}
}

func TestCoordinatorState_Persistence(t *testing.T) {
	// Initialize coordinator state
	coordinator.InitCoordinatorState()

	// Create a verification state
	vs := &coordinator.VerificationState{
		TaskID:            "test-task-3",
		VerificationCount: 0,
		StartedAt:         time.Now(),
		Status:            "pending_llm",
	}

	// Save verification state (will be no-op without DB)
	if err := coordinator.SaveVerificationState(vs); err != nil {
		t.Errorf("SaveVerificationState failed: %v", err)
	}

	// Get verification state (will return nil without DB)
	retrieved, err := coordinator.GetVerificationState("test-task-3")
	if err != nil {
		t.Errorf("GetVerificationState failed: %v", err)
	}
	// Without actual DB, this will be nil - that's expected
	_ = retrieved
}

func TestMaxVerificationAttempts(t *testing.T) {
	if coordinator.MaxVerificationAttempts != 3 {
		t.Errorf("Expected MaxVerificationAttempts to be 3, got %d", coordinator.MaxVerificationAttempts)
	}
}

func TestMaxConcurrentVerifications(t *testing.T) {
	if coordinator.MaxConcurrentVerifications != 3 {
		t.Errorf("Expected MaxConcurrentVerifications to be 3, got %d", coordinator.MaxConcurrentVerifications)
	}
}

func TestVerificationState_Status(t *testing.T) {
	if coordinator.StatusPendingLLM != "pending_llm" {
		t.Errorf("Expected StatusPendingLLM to be 'pending_llm', got '%s'", coordinator.StatusPendingLLM)
	}
	if coordinator.StatusVerified != "verified" {
		t.Errorf("Expected StatusVerified to be 'verified', got '%s'", coordinator.StatusVerified)
	}
	if coordinator.StatusFailed != "failed" {
		t.Errorf("Expected StatusFailed to be 'failed', got '%s'", coordinator.StatusFailed)
	}
}

func TestVerifyTask_SimpleStrategy(t *testing.T) {
	coordinator.InitCoordinatorState()

	task := &types.Task{
		ID:                   "test-task-simple",
		Description:          "Simple strategy test",
		State:                types.TaskStateReview,
		VerificationStrategy: "simple",
	}

	coordinator.CoordinatorState.AddTask(task)

	if err := coordinator.VerifyTask(task); err != nil {
		t.Fatalf("VerifyTask failed: %v", err)
	}

	if task.State != types.TaskStateDone {
		t.Errorf("Expected task to be done after simple verification, got %s", task.State)
	}
}

func TestInMemoryCoordinatorState(t *testing.T) {
	coordinator.InitCoordinatorState()

	// Test AddTask
	task := &types.Task{
		ID:        "test-task-mem",
		State:     types.TaskStatePending,
		CreatedAt: time.Now(),
	}
	coordinator.CoordinatorState.AddTask(task)

	// Test GetTask
	retrieved, found := coordinator.CoordinatorState.GetTask("test-task-mem")
	if !found {
		t.Error("Expected to find task")
	}
	if retrieved.ID != task.ID {
		t.Errorf("Expected task ID %s, got %s", task.ID, retrieved.ID)
	}

	// Test GetTasksByState
	tasks := coordinator.CoordinatorState.GetTasksByState("pending")
	if len(tasks) == 0 {
		t.Error("Expected to find tasks in pending state")
	}

	// Test UpdateTask
	task.State = types.TaskStateInProgress
	coordinator.CoordinatorState.UpdateTask(task)

	retrieved, _ = coordinator.CoordinatorState.GetTask("test-task-mem")
	if retrieved.State != types.TaskStateInProgress {
		t.Errorf("Expected updated state, got %s", retrieved.State)
	}

	// Test GetAllTasks
	allTasks := coordinator.CoordinatorState.GetAllTasks()
	if len(allTasks) == 0 {
		t.Error("Expected to find tasks")
	}
}
