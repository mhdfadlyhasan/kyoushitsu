package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/mhdfadlyhasan/study-companion/internal/auth"
	"github.com/mhdfadlyhasan/study-companion/internal/store"
)

func createTestClass(t *testing.T, h http.Handler, teacherToken, name string) *store.Class {
	t.Helper()

	rec := doJSON(t, h, http.MethodPost, "/api/classes", map[string]string{"name": name}, teacherToken)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create class status = %d, want 201 (body %s)", rec.Code, rec.Body)
	}
	var detail classDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatalf("decode class: %v", err)
	}
	if detail.Class == nil {
		t.Fatal("expected class in response")
	}
	return detail.Class
}

func TestClassRoleGates(t *testing.T) {
	st, h := newTestRouter(t)
	adminID := insertUser(t, st, "Admin", "admin@example.com", "secret", auth.RoleAdmin)
	teacherID := insertUser(t, st, "Ana", "ana@example.com", "secret", auth.RoleTeacher)
	studentID := insertUser(t, st, "Bob", "bob@example.com", "secret", auth.RoleStudent)

	admin := tokenFor(t, adminID, auth.RoleAdmin)
	teacher := tokenFor(t, teacherID, auth.RoleTeacher)
	student := tokenFor(t, studentID, auth.RoleStudent)

	if rec := doJSON(t, h, http.MethodPost, "/api/classes", map[string]string{"name": "Algebra"}, student); rec.Code != http.StatusForbidden {
		t.Fatalf("student create status = %d, want 403", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/classes", map[string]string{"name": "Algebra"}, admin); rec.Code != http.StatusForbidden {
		t.Fatalf("admin create status = %d, want 403", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/classes", map[string]string{"name": "Algebra"}, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous create status = %d, want 401", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/classes", map[string]string{"name": "  "}, teacher); rec.Code != http.StatusBadRequest {
		t.Fatalf("blank name status = %d, want 400", rec.Code)
	}

	class := createTestClass(t, h, teacher, "Algebra")

	if rec := doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{"code": class.JoinCode}, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous join status = %d, want 401", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{"code": class.JoinCode}, teacher); rec.Code != http.StatusForbidden {
		t.Fatalf("teacher join status = %d, want 403", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{"code": class.JoinCode}, student); rec.Code != http.StatusOK {
		t.Fatalf("student join status = %d, want 200 (body %s)", rec.Code, rec.Body)
	}

	if rec := doJSON(t, h, http.MethodGet, "/api/classes", nil, teacher); rec.Code != http.StatusOK {
		t.Fatalf("teacher list status = %d, want 200", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodGet, "/api/classes", nil, student); rec.Code != http.StatusOK {
		t.Fatalf("student list status = %d, want 200", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodGet, "/api/classes", nil, admin); rec.Code != http.StatusForbidden {
		t.Fatalf("admin list status = %d, want 403", rec.Code)
	}
}

func TestClassCreateJoinFlow(t *testing.T) {
	st, h := newTestRouter(t)
	teacherID := insertUser(t, st, "Ana", "ana@example.com", "secret", auth.RoleTeacher)
	studentID := insertUser(t, st, "Bob", "bob@example.com", "secret", auth.RoleStudent)

	teacher := tokenFor(t, teacherID, auth.RoleTeacher)
	student := tokenFor(t, studentID, auth.RoleStudent)

	class := createTestClass(t, h, teacher, "  Algebra  ")
	if class.Name != "Algebra" {
		t.Fatalf("class name = %q, want Algebra", class.Name)
	}
	if len(class.JoinCode) != 7 || class.JoinCode[3] != '-' {
		t.Fatalf("join_code = %q, want XXX-XXX", class.JoinCode)
	}

	rec := doJSON(t, h, http.MethodGet, "/api/classes", nil, student)
	var before []*store.Class
	if err := json.Unmarshal(rec.Body.Bytes(), &before); err != nil {
		t.Fatalf("decode student classes: %v", err)
	}
	if len(before) != 0 {
		t.Fatalf("student classes before join = %+v, want empty", before)
	}

	rec = doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{"code": " " + class.JoinCode + " "}, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("join status = %d, want 200 (body %s)", rec.Code, rec.Body)
	}

	for i := 0; i < 2; i++ {
		if rec := doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{"code": class.JoinCode}, student); rec.Code != http.StatusOK {
			t.Fatalf("re-join %d status = %d, want 200", i+1, rec.Code)
		}
	}

	rec = doJSON(t, h, http.MethodGet, "/api/classes", nil, student)
	var after []*store.Class
	if err := json.Unmarshal(rec.Body.Bytes(), &after); err != nil {
		t.Fatalf("decode student classes: %v", err)
	}
	if len(after) != 1 || after[0].ID != class.ID {
		t.Fatalf("student classes after join = %+v, want one class %d", after, class.ID)
	}

	if rec := doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{"code": "NOPE-99"}, student); rec.Code != http.StatusNotFound {
		t.Fatalf("invalid code status = %d, want 404", rec.Code)
	}
	if rec := doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{}, student); rec.Code != http.StatusBadRequest {
		t.Fatalf("missing code status = %d, want 400", rec.Code)
	}
}

func TestClassDetailAccess(t *testing.T) {
	st, h := newTestRouter(t)
	teacherID := insertUser(t, st, "Ana", "ana@example.com", "secret", auth.RoleTeacher)
	otherTeacherID := insertUser(t, st, "Eve", "eve@example.com", "secret", auth.RoleTeacher)
	studentID := insertUser(t, st, "Bob", "bob@example.com", "secret", auth.RoleStudent)
	otherStudentID := insertUser(t, st, "Cara", "cara@example.com", "secret", auth.RoleStudent)
	adminID := insertUser(t, st, "Admin", "admin@example.com", "secret", auth.RoleAdmin)

	teacher := tokenFor(t, teacherID, auth.RoleTeacher)
	otherTeacher := tokenFor(t, otherTeacherID, auth.RoleTeacher)
	student := tokenFor(t, studentID, auth.RoleStudent)
	otherStudent := tokenFor(t, otherStudentID, auth.RoleStudent)
	admin := tokenFor(t, adminID, auth.RoleAdmin)

	class := createTestClass(t, h, teacher, "Algebra")
	if rec := doJSON(t, h, http.MethodPost, "/api/classes/join", map[string]string{"code": class.JoinCode}, student); rec.Code != http.StatusOK {
		t.Fatalf("join status = %d, want 200", rec.Code)
	}

	path := "/api/classes/" + strconv.FormatInt(class.ID, 10)

	rec := doJSON(t, h, http.MethodGet, path, nil, teacher)
	if rec.Code != http.StatusOK {
		t.Fatalf("owner detail status = %d, want 200", rec.Code)
	}
	var ownerDetail classDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &ownerDetail); err != nil {
		t.Fatalf("decode owner detail: %v", err)
	}
	if ownerDetail.Class == nil || ownerDetail.Class.ID != class.ID {
		t.Fatalf("owner class = %+v, want id %d", ownerDetail.Class, class.ID)
	}
	if len(ownerDetail.Members) != 1 || ownerDetail.Members[0].UserID != studentID {
		t.Fatalf("owner members = %+v, want Bob", ownerDetail.Members)
	}

	rec = doJSON(t, h, http.MethodGet, path, nil, student)
	if rec.Code != http.StatusOK {
		t.Fatalf("member detail status = %d, want 200", rec.Code)
	}
	var memberDetail classDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &memberDetail); err != nil {
		t.Fatalf("decode member detail: %v", err)
	}
	if memberDetail.Members != nil {
		t.Fatalf("student detail must not include members: %+v", memberDetail.Members)
	}

	for name, token := range map[string]string{
		"non-member student": otherStudent,
		"other teacher":      otherTeacher,
		"admin":              admin,
	} {
		if rec := doJSON(t, h, http.MethodGet, path, nil, token); rec.Code != http.StatusForbidden {
			t.Fatalf("%s detail status = %d, want 403", name, rec.Code)
		}
	}

	if rec := doJSON(t, h, http.MethodGet, "/api/classes/999999", nil, teacher); rec.Code != http.StatusNotFound {
		t.Fatalf("missing class status = %d, want 404", rec.Code)
	}
}
