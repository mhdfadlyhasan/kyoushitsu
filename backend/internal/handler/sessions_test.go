package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/mhdfadlyhasan/study-companion/internal/auth"
	"github.com/mhdfadlyhasan/study-companion/internal/store"
)

func sessionPath(sessionID int64) string {
	return "/api/sessions/" + strconv.FormatInt(sessionID, 10)
}

func createTestSession(t *testing.T, h http.Handler, classID int64, teacherToken string) *store.Session {
	t.Helper()

	rec := doJSON(t, h, http.MethodPost, "/api/classes/"+strconv.FormatInt(classID, 10)+"/sessions", nil, teacherToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create session status = %d, want 201 (body %s)", rec.Code, rec.Body)
	}
	var session store.Session
	if err := json.Unmarshal(rec.Body.Bytes(), &session); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	return &session
}

func TestSessionRoleGates(t *testing.T) {
	st, h := newTestRouter(t)
	teacherID := insertUser(t, st, "Ana", "ana@example.com", "secret", auth.RoleTeacher)
	studentID := insertUser(t, st, "Bob", "bob@example.com", "secret", auth.RoleStudent)
	adminID := insertUser(t, st, "Admin", "admin@example.com", "secret", auth.RoleAdmin)

	teacher := tokenFor(t, teacherID, auth.RoleTeacher)
	student := tokenFor(t, studentID, auth.RoleStudent)
	admin := tokenFor(t, adminID, auth.RoleAdmin)

	class := createTestClass(t, h, teacher, "Algebra")
	classSessions := "/api/classes/" + strconv.FormatInt(class.ID, 10) + "/sessions"

	if rec := doJSON(t, h, http.MethodPost, classSessions, nil, student); rec.Code != http.StatusForbidden {
		t.Fatalf("student create session status = %d, want 403", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, classSessions, nil, admin); rec.Code != http.StatusForbidden {
		t.Fatalf("admin create session status = %d, want 403", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, classSessions, nil, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous create session status = %d, want 401", rec.Code)
	}

	session := createTestSession(t, h, class.ID, teacher)

	if rec := doJSON(t, h, http.MethodPost, sessionPath(session.ID)+"/start", nil, student); rec.Code != http.StatusForbidden {
		t.Fatalf("student start status = %d, want 403", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, sessionPath(session.ID)+"/end", nil, admin); rec.Code != http.StatusForbidden {
		t.Fatalf("admin end status = %d, want 403", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, sessionPath(session.ID)+"/start", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous start status = %d, want 401", rec.Code)
	}
}

func TestSessionLifecycleFlow(t *testing.T) {
	st, h := newTestRouter(t)
	teacherID := insertUser(t, st, "Ana", "ana@example.com", "secret", auth.RoleTeacher)
	teacher := tokenFor(t, teacherID, auth.RoleTeacher)

	class := createTestClass(t, h, teacher, "Algebra")
	session := createTestSession(t, h, class.ID, teacher)
	if session.Status != store.SessionStatusScheduled {
		t.Fatalf("new session status = %q, want scheduled", session.Status)
	}

	rec := doJSON(t, h, http.MethodPost, sessionPath(session.ID)+"/start", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("start status = %d, want 200 (body %s)", rec.Code, rec.Body)
	}
	var started store.Session
	if err := json.Unmarshal(rec.Body.Bytes(), &started); err != nil {
		t.Fatalf("decode started session: %v", err)
	}
	if started.Status != store.SessionStatusLive || started.StartedAt == nil {
		t.Fatalf("started session = %+v, want live with started_at", started)
	}

	rec = doJSON(t, h, http.MethodPost, sessionPath(session.ID)+"/end", nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("end status = %d, want 200 (body %s)", rec.Code, rec.Body)
	}
	var ended store.Session
	if err := json.Unmarshal(rec.Body.Bytes(), &ended); err != nil {
		t.Fatalf("decode ended session: %v", err)
	}
	if ended.Status != store.SessionStatusEnded || ended.EndedAt == nil {
		t.Fatalf("ended session = %+v, want ended with ended_at", ended)
	}

	if rec := doJSON(t, h, http.MethodPost, sessionPath(session.ID)+"/start", nil, teacher); rec.Code != http.StatusConflict {
		t.Fatalf("start ended session status = %d, want 409", rec.Code)
	}
}

func TestSessionOwnership(t *testing.T) {
	st, h := newTestRouter(t)
	teacherID := insertUser(t, st, "Ana", "ana@example.com", "secret", auth.RoleTeacher)
	otherTeacherID := insertUser(t, st, "Eve", "eve@example.com", "secret", auth.RoleTeacher)

	teacher := tokenFor(t, teacherID, auth.RoleTeacher)
	otherTeacher := tokenFor(t, otherTeacherID, auth.RoleTeacher)

	class := createTestClass(t, h, teacher, "Algebra")
	session := createTestSession(t, h, class.ID, teacher)

	if rec := doJSON(t, h, http.MethodPost, sessionPath(session.ID)+"/start", nil, otherTeacher); rec.Code != http.StatusForbidden {
		t.Fatalf("non-owner start status = %d, want 403", rec.Code)
	}

	classSessions := "/api/classes/" + strconv.FormatInt(class.ID, 10) + "/sessions"
	if rec := doJSON(t, h, http.MethodPost, classSessions, nil, otherTeacher); rec.Code != http.StatusForbidden {
		t.Fatalf("non-owner create session status = %d, want 403", rec.Code)
	}
}

func TestSessionReadAccess(t *testing.T) {
	st, h := newTestRouter(t)
	teacherID := insertUser(t, st, "Ana", "ana@example.com", "secret", auth.RoleTeacher)
	studentID := insertUser(t, st, "Bob", "bob@example.com", "secret", auth.RoleStudent)
	otherStudentID := insertUser(t, st, "Cara", "cara@example.com", "secret", auth.RoleStudent)
	otherTeacherID := insertUser(t, st, "Eve", "eve@example.com", "secret", auth.RoleTeacher)
	adminID := insertUser(t, st, "Admin", "admin@example.com", "secret", auth.RoleAdmin)

	teacher := tokenFor(t, teacherID, auth.RoleTeacher)
	student := tokenFor(t, studentID, auth.RoleStudent)
	otherStudent := tokenFor(t, otherStudentID, auth.RoleStudent)
	otherTeacher := tokenFor(t, otherTeacherID, auth.RoleTeacher)
	admin := tokenFor(t, adminID, auth.RoleAdmin)

	class := createTestClass(t, h, teacher, "Algebra")
	if rec := doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{"code": class.JoinCode}, student); rec.Code != http.StatusOK {
		t.Fatalf("join status = %d, want 200", rec.Code)
	}
	session := createTestSession(t, h, class.ID, teacher)

	if rec := doJSON(t, h, http.MethodGet, sessionPath(session.ID), nil, teacher); rec.Code != http.StatusOK {
		t.Fatalf("owner get status = %d, want 200", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodGet, sessionPath(session.ID), nil, student); rec.Code != http.StatusOK {
		t.Fatalf("member get status = %d, want 200", rec.Code)
	}

	for name, token := range map[string]string{
		"non-member student": otherStudent,
		"other teacher":      otherTeacher,
		"admin":              admin,
	} {
		if rec := doJSON(t, h, http.MethodGet, sessionPath(session.ID), nil, token); rec.Code != http.StatusForbidden {
			t.Fatalf("%s get status = %d, want 403", name, rec.Code)
		}
	}

	if rec := doJSON(t, h, http.MethodGet, sessionPath(999), nil, teacher); rec.Code != http.StatusNotFound {
		t.Fatalf("missing session get status = %d, want 404", rec.Code)
	}
}

func TestListSessionsAccess(t *testing.T) {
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
	createTestSession(t, h, class.ID, teacher)

	classSessions := "/api/classes/" + strconv.FormatInt(class.ID, 10) + "/sessions"

	rec := doJSON(t, h, http.MethodGet, classSessions, nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("owner list status = %d, want 200", rec.Code)
	}
	var ownerSessions []*store.Session
	if err := json.Unmarshal(rec.Body.Bytes(), &ownerSessions); err != nil {
		t.Fatalf("decode owner sessions: %v", err)
	}
	if len(ownerSessions) != 1 {
		t.Fatalf("owner sessions = %d, want 1", len(ownerSessions))
	}

	if rec := doJSON(t, h, http.MethodGet, classSessions, nil, student); rec.Code != http.StatusOK {
		t.Fatalf("member list status = %d, want 200", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodGet, classSessions, nil, otherStudent); rec.Code != http.StatusForbidden {
		t.Fatalf("non-member list status = %d, want 403", rec.Code)
	}
}
