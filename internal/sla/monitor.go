package sla

import (
	"database/sql"
	"time"
)

// SLAMetrics holds SLA monitoring data
type SLAMetrics struct {
	TaskID            string
	EstimatedDuration  time.Duration // expected duration
	ActualDuration     time.Duration // actual time taken
	Breached           bool          // true if actual > estimated
	StartedAt          time.Time
	CompletedAt        *time.Time
}

// SLAAlert represents an SLA breach alert
type SLAAlert struct {
	TaskID         string    `json:"task_id"`
	BreachType     string    `json:"breach_type"` // "time_overrun", "deadline_miss"
	Message        string    `json:"message"`
	EstimatedDur   string    `json:"estimated_duration"`
	ActualDur      string    `json:"actual_duration"`
	OverrunPercent float64   `json:"overrun_percent"`
	Timestamp      time.Time `json:"timestamp"`
}

// Monitor tracks SLA metrics for tasks
type Monitor struct {
	db *sql.DB
}

// NewMonitor creates a new SLA monitor
func NewMonitor(db *sql.DB) *Monitor {
	return &Monitor{db: db}
}

// CheckSLA checks if a task has breached its SLA
func (m *Monitor) CheckSLA(taskID string, estimatedDuration time.Duration, startedAt time.Time) (*SLAAlert, error) {
	actualDuration := time.Since(startedAt)
	breached := actualDuration > estimatedDuration

	if !breached {
		return nil, nil
	}

	overrunPercent := float64(actualDuration-estimatedDuration) / float64(estimatedDuration) * 100

	alert := &SLAAlert{
		TaskID:         taskID,
		BreachType:     "time_overrun",
		Message:        "Task exceeded estimated duration",
		EstimatedDur:   estimatedDuration.String(),
		ActualDur:      actualDuration.String(),
		OverrunPercent: overrunPercent,
		Timestamp:      time.Now(),
	}

	// Log the alert to SLA alerts table
	m.logAlert(alert)

	return alert, nil
}

// logAlert records an SLA alert to the database
func (m *Monitor) logAlert(alert *SLAAlert) error {
	query := `INSERT INTO sla_alerts (task_id, breach_type, message, estimated_duration, actual_duration, overrun_percent, timestamp)
			  VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := m.db.Exec(query, alert.TaskID, alert.BreachType, alert.Message, alert.EstimatedDur, alert.ActualDur, alert.OverrunPercent, alert.Timestamp)
	return err
}

// RecordTaskCompletion records task completion for SLA tracking
func (m *Monitor) RecordTaskCompletion(taskID string, estimatedDuration, actualDuration time.Duration) error {
	query := `INSERT INTO sla_task_history (task_id, estimated_duration, actual_duration, completed_at, success)
			  VALUES (?, ?, ?, ?, ?)`

	success := actualDuration <= estimatedDuration
	_, err := m.db.Exec(query, taskID, estimatedDuration.String(), actualDuration.String(), time.Now(), success)
	return err
}

// GetStats returns SLA statistics
func (m *Monitor) GetStats() (total, done int, avgDuration float64, successRate float64, err error) {
	// Get total tasks
	err = m.db.QueryRow(`SELECT COUNT(*) FROM coordinated_tasks`).Scan(&total)
	if err != nil {
		return 0, 0, 0, 0, err
	}

	// Get done tasks
	err = m.db.QueryRow(`SELECT COUNT(*) FROM coordinated_tasks WHERE state = 'done'`).Scan(&done)
	if err != nil {
		return 0, 0, 0, 0, err
	}

	// Calculate average duration from SLA history
	row := m.db.QueryRow(`SELECT AVG(actual_duration_seconds) FROM sla_task_history WHERE actual_duration_seconds > 0`)
	var avgDur sql.NullFloat64
	if err := row.Scan(&avgDur); err == nil && avgDur.Valid {
		avgDuration = avgDur.Float64
	}

	// Calculate success rate
	row = m.db.QueryRow(`SELECT COUNT(*) * 1.0 / NULLIF((SELECT COUNT(*) FROM sla_task_history), 0) FROM sla_task_history WHERE success = 1`)
	var rate sql.NullFloat64
	if err := row.Scan(&rate); err == nil && rate.Valid {
		successRate = rate.Float64 * 100
	}

	return total, done, avgDuration, successRate, nil
}

// GetTasksByState returns task counts grouped by state
func (m *Monitor) GetTasksByState() (map[string]int, error) {
	query := `SELECT state, COUNT(*) as count FROM coordinated_tasks GROUP BY state`

	rows, err := m.db.Query(query)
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

// GetRecentAlerts retrieves recent SLA alerts
func (m *Monitor) GetRecentAlerts(limit int) ([]SLAAlert, error) {
	query := `SELECT task_id, breach_type, message, estimated_duration, actual_duration, overrun_percent, timestamp
			  FROM sla_alerts ORDER BY timestamp DESC LIMIT ?`

	rows, err := m.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []SLAAlert
	for rows.Next() {
		var a SLAAlert
		if err := rows.Scan(&a.TaskID, &a.BreachType, &a.Message, &a.EstimatedDur, &a.ActualDur, &a.OverrunPercent, &a.Timestamp); err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, nil
}

// ParseDuration parses a duration string (e.g., "1h30m")
func ParseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}