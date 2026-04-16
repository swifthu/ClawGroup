package task

import (
	"database/sql"
	"time"
)

// Comment represents a task comment
type Comment struct {
	ID             string    `json:"id"`
	TaskID         string    `json:"task_id"`
	Author         string    `json:"author"`
	Content        string    `json:"content"`
	ParentCommentID *string  `json:"parent_comment_id,omitempty"` // for threading
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// AddComment adds a comment to a task
func AddComment(db *sql.DB, comment *Comment) error {
	comment.ID = generateID()
	comment.CreatedAt = time.Now()
	comment.UpdatedAt = time.Now()

	query := `INSERT INTO task_comments (id, task_id, author, content, parent_comment_id, created_at, updated_at)
			  VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := db.Exec(query, comment.ID, comment.TaskID, comment.Author, comment.Content, comment.ParentCommentID, comment.CreatedAt, comment.UpdatedAt)
	return err
}

// GetComments retrieves all comments for a task
func GetComments(db *sql.DB, taskID string) ([]Comment, error) {
	query := `SELECT id, task_id, author, content, parent_comment_id, created_at, updated_at
			  FROM task_comments WHERE task_id = ? ORDER BY created_at ASC`

	rows, err := db.Query(query, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		var parentID sql.NullString
		err := rows.Scan(&c.ID, &c.TaskID, &c.Author, &c.Content, &parentID, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		if parentID.Valid {
			c.ParentCommentID = &parentID.String
		}
		comments = append(comments, c)
	}
	return comments, nil
}

// GetCommentByID retrieves a single comment by ID
func GetCommentByID(db *sql.DB, commentID string) (*Comment, error) {
	query := `SELECT id, task_id, author, content, parent_comment_id, created_at, updated_at
			  FROM task_comments WHERE id = ?`

	var c Comment
	var parentID sql.NullString
	err := db.QueryRow(query, commentID).Scan(&c.ID, &c.TaskID, &c.Author, &c.Content, &parentID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if parentID.Valid {
		c.ParentCommentID = &parentID.String
	}
	return &c, nil
}

// UpdateComment updates a comment's content
func UpdateComment(db *sql.DB, commentID, content string) error {
	query := `UPDATE task_comments SET content = ?, updated_at = ? WHERE id = ?`
	_, err := db.Exec(query, content, time.Now(), commentID)
	return err
}

// DeleteComment deletes a comment
func DeleteComment(db *sql.DB, commentID string) error {
	query := `DELETE FROM task_comments WHERE id = ?`
	_, err := db.Exec(query, commentID)
	return err
}

// GetThreadReplies gets all replies to a comment (thread)
func GetThreadReplies(db *sql.DB, parentCommentID string) ([]Comment, error) {
	query := `SELECT id, task_id, author, content, parent_comment_id, created_at, updated_at
			  FROM task_comments WHERE parent_comment_id = ? ORDER BY created_at ASC`

	rows, err := db.Query(query, parentCommentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var replies []Comment
	for rows.Next() {
		var c Comment
		var pid sql.NullString
		err := rows.Scan(&c.ID, &c.TaskID, &c.Author, &c.Content, &pid, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		if pid.Valid {
			c.ParentCommentID = &pid.String
		}
		replies = append(replies, c)
	}
	return replies, nil
}

// generateID generates a unique ID for comments
func generateID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
	}
	return string(b)
}