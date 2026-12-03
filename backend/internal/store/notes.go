package store

import (
	"fmt"
	"time"
)

// Note is a text-only message a teacher sends to students during a session.
type Note struct {
	ID        int64     `json:"id"`
	SessionID int64     `json:"session_id"`
	TeacherID int64     `json:"teacher_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

const noteColumns = `id, session_id, teacher_id, body, created_at`

// CreateNote inserts a note and returns it.
func (s *Store) CreateNote(sessionID, teacherID int64, body string) (*Note, error) {
	var note Note
	err := s.DB.QueryRow(
		`INSERT INTO notes (session_id, teacher_id, body)
		 VALUES ($1, $2, $3)
		 RETURNING `+noteColumns,
		sessionID, teacherID, body,
	).Scan(&note.ID, &note.SessionID, &note.TeacherID, &note.Body, &note.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create note: %w", err)
	}
	return &note, nil
}

// ListNotesForSession returns a session's notes ordered oldest first.
func (s *Store) ListNotesForSession(sessionID int64) ([]*Note, error) {
	rows, err := s.DB.Query(
		`SELECT `+noteColumns+` FROM notes WHERE session_id = $1 ORDER BY created_at, id`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	defer rows.Close()

	notes := make([]*Note, 0)
	for rows.Next() {
		var note Note
		if err := rows.Scan(&note.ID, &note.SessionID, &note.TeacherID, &note.Body, &note.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}
		notes = append(notes, &note)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	return notes, nil
}
