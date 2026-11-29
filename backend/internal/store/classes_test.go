package store

import (
	"errors"
	"testing"
)

func insertClassUser(t *testing.T, st *Store, name, email, role string) int64 {
	t.Helper()

	var id int64
	err := st.DB.QueryRow(
		`INSERT INTO users (name, email, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING id`,
		name, email, "hash", role,
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
	return id
}

func TestNormalizeJoinCode(t *testing.T) {
	cases := map[string]string{
		"  xk4-9tq ": "XK4-9TQ",
		"xk4 9tq":    "XK4-9TQ",
		"ABC-DEF":    "ABC-DEF",
		"abcdef":     "ABC-DEF",
		"":           "",
	}
	for input, want := range cases {
		if got := NormalizeJoinCode(input); got != want {
			t.Fatalf("NormalizeJoinCode(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestCreateListAndJoinClass(t *testing.T) {
	st := openTestStore(t)
	teacherID := insertClassUser(t, st, "Ana", "ana@example.com", "teacher")
	studentID := insertClassUser(t, st, "Bob", "bob@example.com", "student")

	created, err := st.CreateClass(teacherID, "Algebra", "abc-def")
	if err != nil {
		t.Fatalf("CreateClass: %v", err)
	}
	if created.ID == 0 || created.Name != "Algebra" || created.TeacherID != teacherID {
		t.Fatalf("created = %+v, want name Algebra owned by %d", created, teacherID)
	}
	if created.JoinCode != "ABC-DEF" {
		t.Fatalf("join_code = %q, want ABC-DEF", created.JoinCode)
	}
	if created.CreatedAt.IsZero() {
		t.Fatal("expected created_at to be parsed")
	}

	owned, err := st.ListClassesForTeacher(teacherID)
	if err != nil {
		t.Fatalf("ListClassesForTeacher: %v", err)
	}
	if len(owned) != 1 || owned[0].ID != created.ID {
		t.Fatalf("teacher classes = %+v, want one class %d", owned, created.ID)
	}

	joined, err := st.ListClassesForStudent(studentID)
	if err != nil {
		t.Fatalf("ListClassesForStudent: %v", err)
	}
	if len(joined) != 0 {
		t.Fatalf("student classes before join = %+v, want empty", joined)
	}

	class, err := st.JoinClassByCode(" abc def ", studentID)
	if err != nil {
		t.Fatalf("JoinClassByCode: %v", err)
	}
	if class.ID != created.ID {
		t.Fatalf("joined class = %d, want %d", class.ID, created.ID)
	}

	joined, err = st.ListClassesForStudent(studentID)
	if err != nil {
		t.Fatalf("ListClassesForStudent: %v", err)
	}
	if len(joined) != 1 || joined[0].ID != created.ID {
		t.Fatalf("student classes = %+v, want one class %d", joined, created.ID)
	}

	members, err := st.ListClassMembers(created.ID)
	if err != nil {
		t.Fatalf("ListClassMembers: %v", err)
	}
	if len(members) != 1 || members[0].UserID != studentID || members[0].Name != "Bob" {
		t.Fatalf("members = %+v, want Bob", members)
	}
	if members[0].Email != "bob@example.com" || members[0].JoinedAt.IsZero() {
		t.Fatalf("member = %+v, want email and joined_at", members[0])
	}

	member, err := st.IsClassMember(created.ID, studentID)
	if err != nil {
		t.Fatalf("IsClassMember: %v", err)
	}
	if !member {
		t.Fatal("IsClassMember = false, want true")
	}
	member, err = st.IsClassMember(created.ID, teacherID)
	if err != nil {
		t.Fatalf("IsClassMember teacher: %v", err)
	}
	if member {
		t.Fatal("teacher should not be a class member")
	}
}

func TestJoinClassByCodeIsIdempotent(t *testing.T) {
	st := openTestStore(t)
	teacherID := insertClassUser(t, st, "Ana", "ana@example.com", "teacher")
	studentID := insertClassUser(t, st, "Bob", "bob@example.com", "student")

	class, err := st.CreateClass(teacherID, "Algebra", "ABC-DEF")
	if err != nil {
		t.Fatalf("CreateClass: %v", err)
	}

	for i := 0; i < 2; i++ {
		if _, err := st.JoinClassByCode(class.JoinCode, studentID); err != nil {
			t.Fatalf("JoinClassByCode attempt %d: %v", i+1, err)
		}
	}

	members, err := st.ListClassMembers(class.ID)
	if err != nil {
		t.Fatalf("ListClassMembers: %v", err)
	}
	if len(members) != 1 {
		t.Fatalf("members = %d, want 1 after re-join", len(members))
	}
}

func TestClassLookupsNotFound(t *testing.T) {
	st := openTestStore(t)
	teacherID := insertClassUser(t, st, "Ana", "ana@example.com", "teacher")
	studentID := insertClassUser(t, st, "Bob", "bob@example.com", "student")

	if _, err := st.GetClass(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetClass error = %v, want ErrNotFound", err)
	}
	if _, err := st.JoinClassByCode("NOPE-00", studentID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("JoinClassByCode error = %v, want ErrNotFound", err)
	}

	if _, err := st.CreateClass(teacherID, "Algebra", "ABC-DEF"); err != nil {
		t.Fatalf("CreateClass: %v", err)
	}
	if _, err := st.CreateClass(teacherID, "Geometry", "abc-def"); !errors.Is(err, ErrDuplicateJoinCode) {
		t.Fatalf("duplicate join code error = %v, want ErrDuplicateJoinCode", err)
	}
}
