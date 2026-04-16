package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"clawgroup/internal/coordinator"
	"clawgroup/internal/dashboard"
	"clawgroup/pkg/types"
)

func main() {
	addr := flag.String("addr", ":8080", "Dashboard server address")
	dbPath := flag.String("db", "./clawgroup.db", "Database path")
	flag.Parse()
	_ = *dbPath // dbPath may be used later for database initialization

	// Initialize coordinator state
	coordinator.InitCoordinatorState()
	log.Println("Coordinator state initialized")

	// Add some sample data for testing
	addSampleData()

	// Create and start dashboard server
	server := dashboard.NewServer(*addr)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutdown signal received")
		server.Shutdown()
	}()

	log.Printf("Starting dashboard server on %s", *addr)
	if err := server.Start(); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func addSampleData() {
	now := time.Now()

	// Add sample agents
	agents := []*types.Agent{
		{ID: "agent-1", Status: types.AgentStatusBusy, CurrentTask: "task-abc", LastActive: now},
		{ID: "agent-2", Status: types.AgentStatusIdle, CurrentTask: "", LastActive: now},
		{ID: "agent-3", Status: types.AgentStatusOffline, CurrentTask: "", LastActive: now},
	}

	for _, a := range agents {
		coordinator.CoordinatorState.AddAgent(a)
	}

	// Add sample tasks
	tasks := []*types.Task{
		{ID: "task-1", State: types.TaskStateDone, Priority: "high", Assignee: "agent-1", CreatedAt: now, UpdatedAt: now},
		{ID: "task-2", State: types.TaskStateDone, Priority: "medium", Assignee: "agent-1", CreatedAt: now, UpdatedAt: now},
		{ID: "task-3", State: types.TaskStateInProgress, Priority: "high", Assignee: "agent-1", CreatedAt: now, UpdatedAt: now},
		{ID: "task-4", State: types.TaskStateReview, Priority: "medium", Assignee: "agent-2", CreatedAt: now, UpdatedAt: now},
		{ID: "task-5", State: types.TaskStatePending, Priority: "low", Assignee: "", CreatedAt: now, UpdatedAt: now},
		{ID: "task-6", State: types.TaskStatePending, Priority: "medium", Assignee: "", CreatedAt: now, UpdatedAt: now},
		{ID: "task-7", State: types.TaskStateBlocked, Priority: "high", Assignee: "agent-2", CreatedAt: now, UpdatedAt: now},
		{ID: "task-8", State: types.TaskStateDone, Priority: "low", Assignee: "agent-1", CreatedAt: now, UpdatedAt: now},
	}

	for _, t := range tasks {
		coordinator.CoordinatorState.AddTask(t)
	}

	log.Printf("Added %d sample agents and %d sample tasks", len(agents), len(tasks))
}
