package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrDuplicateJoinCode is returned when a generated join code already exists.
var ErrDuplicateJoinCode = errors.New("duplicate join code")

// Class is a durable group of students owned by a teacher.
type Class struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	TeacherID int64     `json:"teacher_id"`
	JoinCode  string    `json:"join_code"`
	CreatedAt time.Time `json:"created_at"`
}

// ClassMember is a student enrolled in a class.
type ClassMember struct {
	UserID   int64     `json:"user_id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	JoinedAt time.Time `json:"joined_at"`
}

const classColumns = `id, name, teacher_id, join_code, created_at`

// NormalizeJoinCode canonicalizes a join code for storage and lookup.
func NormalizeJoinCode(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	var b strings.Builder
	for _, r := range code {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	compact := b.String()
	if len(compact) == 6 {
		return compact[:3] + "-" + compact[3:]
	}
	return compact
}

// CreateClass inserts a class and returns it.
func (s *Store) CreateClass(teacherID int64, name, joinCode string) (*Class, error) {
	var class Class
	err := s.DB.QueryRow(
		`INSERT INTO classes (name, teacher_id, join_code)
		 VALUES ($1, $2, $3)
		 RETURNING `+classColumns,
		name, teacherID, NormalizeJoinCode(joinCode),
	).Scan(&class.ID, &class.Name, &class.TeacherID, &class.JoinCode, &class.CreatedAt)
	if isUniqueViolation(err) {
		return nil, ErrDuplicateJoinCode
	}
	if err != nil {
		return nil, fmt.Errorf("create class: %w", err)
	}
	return &class, nil
}

// ListClassesForTeacher returns the classes owned by a teacher.
func (s *Store) ListClassesForTeacher(teacherID int64) ([]*Class, error) {
	return s.listClasses(
		`SELECT `+classColumns+` FROM classes WHERE teacher_id = $1 ORDER BY created_at, id`,
		teacherID,
	)
}

// ListClassesForStudent returns the classes a student has joined.
func (s *Store) ListClassesForStudent(studentID int64) ([]*Class, error) {
	return s.listClasses(
		`SELECT c.id, c.name, c.teacher_id, c.join_code, c.created_at
		 FROM classes c
		 JOIN class_members m ON m.class_id = c.id
		 WHERE m.user_id = $1
		 ORDER BY m.joined_at, c.id`,
		studentID,
	)
}

// GetClass returns the class with the given id.
func (s *Store) GetClass(id int64) (*Class, error) {
	var class Class
	err := s.DB.QueryRow(
		`SELECT `+classColumns+` FROM classes WHERE id = $1`, id,
	).Scan(&class.ID, &class.Name, &class.TeacherID, &class.JoinCode, &class.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get class: %w", err)
	}
	return &class, nil
}

// JoinClassByCode adds a student to the class with the given join code. It is
// idempotent: joining twice leaves a single membership.
func (s *Store) JoinClassByCode(code string, studentID int64) (*Class, error) {
	var class Class
	err := s.DB.QueryRow(
		`SELECT `+classColumns+` FROM classes WHERE join_code = $1`, NormalizeJoinCode(code),
	).Scan(&class.ID, &class.Name, &class.TeacherID, &class.JoinCode, &class.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find class by code: %w", err)
	}

	if _, err := s.DB.Exec(
		`INSERT INTO class_members (class_id, user_id) VALUES ($1, $2)
		 ON CONFLICT (class_id, user_id) DO NOTHING`,
		class.ID, studentID,
	); err != nil {
		return nil, fmt.Errorf("join class: %w", err)
	}

	return &class, nil
}

// ListClassMembers returns the members of a class ordered by join time.
func (s *Store) ListClassMembers(classID int64) ([]*ClassMember, error) {
	rows, err := s.DB.Query(
		`SELECT u.id, u.name, u.email, m.joined_at
		 FROM class_members m
		 JOIN users u ON u.id = m.user_id
		 WHERE m.class_id = $1
		 ORDER BY m.joined_at, u.id`,
		classID,
	)
	if err != nil {
		return nil, fmt.Errorf("list class members: %w", err)
	}
	defer rows.Close()

	members := make([]*ClassMember, 0)
	for rows.Next() {
		var member ClassMember
		if err := rows.Scan(&member.UserID, &member.Name, &member.Email, &member.JoinedAt); err != nil {
			return nil, fmt.Errorf("scan class member: %w", err)
		}
		members = append(members, &member)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list class members: %w", err)
	}
	return members, nil
}

// IsClassMember reports whether a user is enrolled in a class.
func (s *Store) IsClassMember(classID, userID int64) (bool, error) {
	var exists bool
	err := s.DB.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM class_members WHERE class_id = $1 AND user_id = $2)`,
		classID, userID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check class member: %w", err)
	}
	return exists, nil
}

func (s *Store) listClasses(query string, arg any) ([]*Class, error) {
	rows, err := s.DB.Query(query, arg)
	if err != nil {
		return nil, fmt.Errorf("list classes: %w", err)
	}
	defer rows.Close()

	classes := make([]*Class, 0)
	for rows.Next() {
		var class Class
		if err := rows.Scan(&class.ID, &class.Name, &class.TeacherID, &class.JoinCode, &class.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan class: %w", err)
		}
		classes = append(classes, &class)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list classes: %w", err)
	}
	return classes, nil
}
