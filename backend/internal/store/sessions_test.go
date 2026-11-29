package store

import (
	"errors"
	"testing"
)

func createSessionClass(t *testing.T, st *Store, name, email, joinCode string) (classID, teacherID int64) {
	t.Helper()

	teacherID = insertClassUser(t, st, name, email, "teacher")
	class, err := st.CreateClass(teacherID, name, joinCode)
	if err != nil {
		t.Fatalf("CreateClass: %v", err)
	}
	return class.ID, teacherID
}

func TestSessionLifecycle(t *testing.T) {
	st := openTestStore(t)
	classID, _ := createSessionClass(t, st, "Ana", "ana@example.com", "ABC-DEF")

	session, err := st.CreateSession(classID)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if session.ID == 0 || session.ClassID != classID {
		t.Fatalf("session = %+v, want class %d", session, classID)
	}
	if session.Status != SessionStatusScheduled {
		t.Fatalf("status = %q, want scheduled", session.Status)
	}
	if session.CreatedAt.IsZero() {
		t.Fatal("expected created_at")
	}
	if session.StartedAt != nil || session.EndedAt != nil {
		t.Fatalf("new session timestamps = %+v / %+v, want nil", session.StartedAt, session.EndedAt)
	}

	started, err := st.StartSession(session.ID)
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	if started.Status != SessionStatusLive {
		t.Fatalf("status after start = %q, want live", started.Status)
	}
	if started.StartedAt == nil {
		t.Fatal("expected started_at after start")
	}
	if started.EndedAt != nil {
		t.Fatalf("ended_at after start = %+v, want nil", started.EndedAt)
	}

	ended, err := st.EndSession(session.ID)
	if err != nil {
		t.Fatalf("EndSession: %v", err)
	}
	if ended.Status != SessionStatusEnded {
		t.Fatalf("status after end = %q, want ended", ended.Status)
	}
	if ended.EndedAt == nil {
		t.Fatal("expected ended_at after end")
	}
}

func TestSessionInvalidTransitions(t *testing.T) {
	st := openTestStore(t)
	classID, _ := createSessionClass(t, st, "Ana", "ana@example.com", "ABC-DEF")

	session, err := st.CreateSession(classID)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	if _, err := st.EndSession(session.ID); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("end scheduled error = %v, want ErrInvalidTransition", err)
	}
	if _, err := st.StartSession(session.ID); err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	if _, err := st.StartSession(session.ID); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("start live error = %v, want ErrInvalidTransition", err)
	}
	if _, err := st.EndSession(session.ID); err != nil {
		t.Fatalf("EndSession: %v", err)
	}
	if _, err := st.StartSession(session.ID); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("start ended error = %v, want ErrInvalidTransition", err)
	}
	if _, err := st.EndSession(session.ID); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("end ended error = %v, want ErrInvalidTransition", err)
	}

	if _, err := st.StartSession(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("start missing error = %v, want ErrNotFound", err)
	}
	if _, err := st.EndSession(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("end missing error = %v, want ErrNotFound", err)
	}
}

func TestListSessionsForClass(t *testing.T) {
	st := openTestStore(t)
	classID, _ := createSessionClass(t, st, "Ana", "ana@example.com", "ABC-DEF")
	otherID, _ := createSessionClass(t, st, "Eve", "eve@example.com", "GHJ-KLM")

	first, err := st.CreateSession(classID)
	if err != nil {
		t.Fatalf("CreateSession 1: %v", err)
	}
	second, err := st.CreateSession(classID)
	if err != nil {
		t.Fatalf("CreateSession 2: %v", err)
	}
	if _, err := st.CreateSession(otherID); err != nil {
		t.Fatalf("CreateSession other: %v", err)
	}

	sessions, err := st.ListSessionsForClass(classID)
	if err != nil {
		t.Fatalf("ListSessionsForClass: %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("sessions = %d, want 2", len(sessions))
	}
	if sessions[0].ID != first.ID || sessions[1].ID != second.ID {
		t.Fatalf("session order = [%d %d], want [%d %d]", sessions[0].ID, sessions[1].ID, first.ID, second.ID)
	}
}

func TestGetSessionNotFound(t *testing.T) {
	st := openTestStore(t)

	if _, err := st.GetSession(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetSession error = %v, want ErrNotFound", err)
	}
}
