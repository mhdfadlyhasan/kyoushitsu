package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Session statuses.
const (
	SessionStatusScheduled = "scheduled"
	SessionStatusLive      = "live"
	SessionStatusEnded     = "ended"
)

// ErrInvalidTransition is returned when a session status change is not allowed.
var ErrInvalidTransition = errors.New("invalid session transition")

// Session is a time-boxed instance of a class.
type Session struct {
	ID        int64      `json:"id"`
	ClassID   int64      `json:"class_id"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	StartedAt *time.Time `json:"started_at"`
	EndedAt   *time.Time `json:"ended_at"`
}

const sessionColumns = `id, class_id, status, created_at, started_at, ended_at`

// CreateSession inserts a new scheduled session for a class.
func (s *Store) CreateSession(classID int64) (*Session, error) {
	return scanSession(s.DB.QueryRow(
		`INSERT INTO sessions (class_id, status) VALUES ($1, $2) RETURNING `+sessionColumns,
		classID, SessionStatusScheduled,
	))
}

// GetSession returns the session with the given id.
func (s *Store) GetSession(id int64) (*Session, error) {
	sess, err := scanSession(s.DB.QueryRow(
		`SELECT `+sessionColumns+` FROM sessions WHERE id = $1`, id,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}
	return sess, nil
}

// ListSessionsForClass returns a class's sessions ordered oldest first.
func (s *Store) ListSessionsForClass(classID int64) ([]*Session, error) {
	rows, err := s.DB.Query(
		`SELECT `+sessionColumns+` FROM sessions WHERE class_id = $1 ORDER BY created_at, id`,
		classID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	sessions := make([]*Session, 0)
	for rows.Next() {
		sess, err := scanSession(rows)
		if err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		sessions = append(sessions, sess)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	return sessions, nil
}

// StartSession transitions a scheduled session to live and records started_at.
func (s *Store) StartSession(id int64) (*Session, error) {
	return s.transitionSession(id, SessionStatusScheduled, SessionStatusLive, "started_at")
}

// EndSession transitions a live session to ended and records ended_at.
func (s *Store) EndSession(id int64) (*Session, error) {
	return s.transitionSession(id, SessionStatusLive, SessionStatusEnded, "ended_at")
}

func (s *Store) transitionSession(id int64, from, to, timestampColumn string) (*Session, error) {
	query := `UPDATE sessions SET status = $2, ` + timestampColumn + ` = now()
	          WHERE id = $1 AND status = $3 RETURNING ` + sessionColumns

	sess, err := scanSession(s.DB.QueryRow(query, id, to, from))
	if errors.Is(err, sql.ErrNoRows) {
		_, getErr := s.GetSession(id)
		if errors.Is(getErr, ErrNotFound) {
			return nil, ErrNotFound
		}
		if getErr != nil {
			return nil, getErr
		}
		return nil, ErrInvalidTransition
	}
	if err != nil {
		return nil, fmt.Errorf("transition session: %w", err)
	}
	return sess, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSession(scanner rowScanner) (*Session, error) {
	var (
		sess               Session
		startedAt, endedAt sql.NullTime
	)
	err := scanner.Scan(&sess.ID, &sess.ClassID, &sess.Status, &sess.CreatedAt, &startedAt, &endedAt)
	if err != nil {
		return nil, err
	}
	if startedAt.Valid {
		sess.StartedAt = &startedAt.Time
	}
	if endedAt.Valid {
		sess.EndedAt = &endedAt.Time
	}
	return &sess, nil
}
