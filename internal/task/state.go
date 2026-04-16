package task

import (
	"fmt"
	"time"
)

// TaskState and constants are declared in model.go

// ValidTransitions maps valid state transitions
var ValidTransitions = map[TaskState][]TaskState{
	StatePending:    {StateInProgress, StateBlocked},
	StateInProgress: {StateReview, StateBlocked},
	StateReview:     {StateDone, StateInProgress, StateBlocked},
	StateDone:       {}, // Terminal state
	StateBlocked:    {StatePending, StateInProgress},
}

// CanTransition checks if a transition from this state to the target state is valid
func (s TaskState) CanTransition(to TaskState) bool {
	allowed, ok := ValidTransitions[s]
	if !ok {
		return false
	}
	for _, t := range allowed {
		if t == to {
			return true
		}
	}
	return false
}

// Transition enforces a valid state transition on a CoordinatedTask
func Transition(t *CoordinatedTask, to TaskState) error {
	if !TaskState(t.State).CanTransition(to) {
		return fmt.Errorf("invalid transition from %s to %s", t.State, to)
	}
	t.State = string(to)
	t.UpdatedAt = time.Now()
	return nil
}

// AllStates returns all possible task states
func AllStates() []TaskState {
	return []TaskState{StatePending, StateInProgress, StateReview, StateDone, StateBlocked}
}

// IsValid checks if the state is valid
func (s TaskState) IsValid() bool {
	switch s {
	case StatePending, StateInProgress, StateReview, StateDone, StateBlocked:
		return true
	}
	return false
}
