package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/mhdfadlyhasan/study-companion/internal/auth"
	"github.com/mhdfadlyhasan/study-companion/internal/store"
)

func TestCreateNoteFlow(t *testing.T) {
	st, h := newTestRouter(t)
	teacherID := insertUser(t, st, "Ana", "ana@example.com", "secret", auth.RoleTeacher)
	studentID := insertUser(t, st, "Bob", "bob@example.com", "secret", auth.RoleStudent)

	teacher := tokenFor(t, teacherID, auth.RoleTeacher)
	student := tokenFor(t, studentID, auth.RoleStudent)

	class := createTestClass(t, h, teacher, "Algebra")
	if rec := doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{"code": class.JoinCode}, student); rec.Code != http.StatusOK {
		t.Fatalf("join status = %d, want 200", rec.Code)
	}
	session := createTestSession(t, h, class.ID, teacher)
	notesPath := sessionPath(session.ID) + "/notes"

	rec := doJSON(t, h, http.MethodPost, notesPath, map[string]string{"body": "  Welcome!  "}, teacher)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create note status = %d, want 201 (body %s)", rec.Code, rec.Body)
	}
	var note store.Note
	if err := json.Unmarshal(rec.Body.Bytes(), &note); err != nil {
		t.Fatalf("decode note: %v", err)
	}
	if note.Body != "Welcome!" {
		t.Fatalf("note body = %q, want Welcome!", note.Body)
	}
	if note.SessionID != session.ID || note.TeacherID != teacherID {
		t.Fatalf("note = %+v, want session %d teacher %d", note, session.ID, teacherID)
	}

	rec = doJSON(t, h, http.MethodGet, notesPath, nil, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("student list notes status = %d, want 200", rec.Code)
	}
	var notes []*store.Note
	if err := json.Unmarshal(rec.Body.Bytes(), &notes); err != nil {
		t.Fatalf("decode notes: %v", err)
	}
	if len(notes) != 1 || notes[0].Body != "Welcome!" {
		t.Fatalf("notes = %+v, want one note", notes)
	}
}

func TestNoteRoleGates(t *testing.T) {
	st, h := newTestRouter(t)
	teacherID := insertUser(t, st, "Ana", "ana@example.com", "secret", auth.RoleTeacher)
	otherTeacherID := insertUser(t, st, "Eve", "eve@example.com", "secret", auth.RoleTeacher)
	studentID := insertUser(t, st, "Bob", "bob@example.com", "secret", auth.RoleStudent)

	teacher := tokenFor(t, teacherID, auth.RoleTeacher)
	otherTeacher := tokenFor(t, otherTeacherID, auth.RoleTeacher)
	student := tokenFor(t, studentID, auth.RoleStudent)

	class := createTestClass(t, h, teacher, "Algebra")
	session := createTestSession(t, h, class.ID, teacher)
	notesPath := sessionPath(session.ID) + "/notes"

	if rec := doJSON(t, h, http.MethodPost, notesPath, map[string]string{"body": "hi"}, student); rec.Code != http.StatusForbidden {
		t.Fatalf("student create note status = %d, want 403", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, notesPath, map[string]string{"body": "hi"}, otherTeacher); rec.Code != http.StatusForbidden {
		t.Fatalf("non-owner create note status = %d, want 403", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, notesPath, map[string]string{"body": "   "}, teacher); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty note status = %d, want 400", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, notesPath, map[string]string{"body": "hi"}, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous create note status = %d, want 401", rec.Code)
	}
}

func TestListNotesAccess(t *testing.T) {
	st, h := newTestRouter(t)
	teacherID := insertUser(t, st, "Ana", "ana@example.com", "secret", auth.RoleTeacher)
	studentID := insertUser(t, st, "Bob", "bob@example.com", "secret", auth.RoleStudent)
	otherStudentID := insertUser(t, st, "Cara", "cara@example.com", "secret", auth.RoleStudent)

	teacher := tokenFor(t, teacherID, auth.RoleTeacher)
	student := tokenFor(t, studentID, auth.RoleStudent)
	otherStudent := tokenFor(t, otherStudentID, auth.RoleStudent)

	class := createTestClass(t, h, teacher, "Algebra")
	if rec := doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{"code": class.JoinCode}, student); rec.Code != http.StatusOK {
		t.Fatalf("join status = %d, want 200", rec.Code)
	}
	session := createTestSession(t, h, class.ID, teacher)
	notesPath := sessionPath(session.ID) + "/notes"

	if rec := doJSON(t, h, http.MethodGet, notesPath, nil, teacher); rec.Code != http.StatusOK {
		t.Fatalf("owner list notes status = %d, want 200", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodGet, notesPath, nil, student); rec.Code != http.StatusOK {
		t.Fatalf("member list notes status = %d, want 200", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodGet, notesPath, nil, otherStudent); rec.Code != http.StatusForbidden {
		t.Fatalf("non-member list notes status = %d, want 403", rec.Code)
	}

	if rec := doJSON(t, h, http.MethodGet, sessionPath(999)+"/notes", nil, teacher); rec.Code != http.StatusNotFound {
		t.Fatalf("missing session notes status = %d, want 404", rec.Code)
	}
}
