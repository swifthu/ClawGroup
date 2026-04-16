package database

import (
	"crypto/rand"
	"database/sql"
	"time"
)

// Delegation represents a task delegation chain entry
type Delegation struct {
	ID         string    `json:"id"`
	TaskID     string    `json:"task_id"`
	FromAgent  string    `json:"from_agent"`
	ToAgent    string    `json:"to_agent"`
	Reason     string    `json:"reason"`
	DelegatedAt time.Time `json:"delegated_at"`
}

// AddDelegation records a task delegation
func AddDelegation(db *sql.DB, taskID, fromAgent, toAgent, reason string) error {
	query := `INSERT INTO task_delegation_chain (id, task_id, from_agent, to_agent, reason, delegated_at)
			  VALUES (?, ?, ?, ?, ?, ?)`

	id := generateDelegationID()
	delegatedAt := time.Now()

	_, err := db.Exec(query, id, taskID, fromAgent, toAgent, reason, delegatedAt)
	return err
}

// GetDelegationChain retrieves the delegation history for a task
func GetDelegationChain(db *sql.DB, taskID string) ([]Delegation, error) {
	query := `SELECT id, task_id, from_agent, to_agent, reason, delegated_at
			  FROM task_delegation_chain WHERE task_id = ? ORDER BY delegated_at ASC`

	rows, err := db.Query(query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var delegations []Delegation
	for rows.Next() {
		var d Delegation
		err := rows.Scan(&d.ID, &d.TaskID, &d.FromAgent, &d.ToAgent, &d.Reason, &d.DelegatedAt)
		if err != nil {
			return nil, err
		}
		delegations = append(delegations, d)
	}
	return delegations, nil
}

// GetAgentDelegations retrieves all delegations for a specific agent
func GetAgentDelegations(db *sql.DB, agentID string) ([]Delegation, error) {
	query := `SELECT id, task_id, from_agent, to_agent, reason, delegated_at
			  FROM task_delegation_chain WHERE from_agent = ? OR to_agent = ? ORDER BY delegated_at DESC`

	rows, err := db.Query(query, agentID, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var delegations []Delegation
	for rows.Next() {
		var d Delegation
		err := rows.Scan(&d.ID, &d.TaskID, &d.FromAgent, &d.ToAgent, &d.Reason, &d.DelegatedAt)
		if err != nil {
			return nil, err
		}
		delegations = append(delegations, d)
	}
	return delegations, nil
}

// GetTaskStats returns task statistics for SLA monitoring
func GetTaskStats(db *sql.DB) (total, done, avgDuration int, successRate float64, err error) {
	// Get total tasks
	err = db.QueryRow(`SELECT COUNT(*) FROM coordinated_tasks`).Scan(&total)
	if err != nil {
		return 0, 0, 0, 0, err
	}

	// Get done tasks
	err = db.QueryRow(`SELECT COUNT(*) FROM coordinated_tasks WHERE state = 'done'`).Scan(&done)
	if err != nil {
		return 0, 0, 0, 0, err
	}

	// Calculate average duration from SLA history
	row := db.QueryRow(`SELECT AVG(actual_duration_seconds) FROM sla_task_history WHERE actual_duration_seconds > 0`)
	var avgDur sql.NullFloat64
	if err := row.Scan(&avgDur); err == nil && avgDur.Valid {
		avgDuration = int(avgDur.Float64)
	}

	// Calculate success rate
	var totalHistory, successCount int
	err = db.QueryRow(`SELECT COUNT(*) FROM sla_task_history`).Scan(&totalHistory)
	if err != nil {
		return 0, 0, 0, 0, err
	}

	if totalHistory > 0 {
		err = db.QueryRow(`SELECT COUNT(*) FROM sla_task_history WHERE success = 1`).Scan(&successCount)
		if err != nil {
			return 0, 0, 0, 0, err
		}
		successRate = float64(successCount) / float64(totalHistory) * 100
	}

	return total, done, avgDuration, successRate, nil
}

// GetTasksByState returns task counts grouped by state
func GetTasksByState(db *sql.DB) (map[string]int, error) {
	query := `SELECT state, COUNT(*) as count FROM coordinated_tasks GROUP BY state`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	states := make(map[string]int)
	for rows.Next() {
		var state string
		var count int
		if err := rows.Scan(&state, &count); err != nil {
			return nil, err
		}
		states[state] = count
	}
	return states, nil
}

// generateDelegationID generates a unique ID for delegations
func generateDelegationID() string {
	return "del-" + time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		// Fallback to weak random
		for i := range b {
			b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
		}
		return string(b)
	}
	for i := range b {
		b[i] = letters[int(b[i])%len(letters)]
	}
	return string(b)
}