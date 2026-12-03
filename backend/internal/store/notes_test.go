package store

import "testing"

func TestCreateAndListNotes(t *testing.T) {
	st := openTestStore(t)
	classID, teacherID := createSessionClass(t, st, "Ana", "ana@example.com", "ABC-DEF")
	otherClassID, otherTeacherID := createSessionClass(t, st, "Eve", "eve@example.com", "GHJ-KLM")

	session, err := st.CreateSession(classID)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	otherSession, err := st.CreateSession(otherClassID)
	if err != nil {
		t.Fatalf("CreateSession other: %v", err)
	}

	note, err := st.CreateNote(session.ID, teacherID, "  Hello class  ")
	if err != nil {
		t.Fatalf("CreateNote: %v", err)
	}
	if note.ID == 0 || note.SessionID != session.ID || note.TeacherID != teacherID {
		t.Fatalf("note = %+v, want session %d teacher %d", note, session.ID, teacherID)
	}
	if note.Body != "  Hello class  " {
		t.Fatalf("body = %q, want preserved", note.Body)
	}
	if note.CreatedAt.IsZero() {
		t.Fatal("expected created_at")
	}

	if _, err := st.CreateNote(otherSession.ID, otherTeacherID, "Other note"); err != nil {
		t.Fatalf("CreateNote other: %v", err)
	}

	notes, err := st.ListNotesForSession(session.ID)
	if err != nil {
		t.Fatalf("ListNotesForSession: %v", err)
	}
	if len(notes) != 1 || notes[0].ID != note.ID {
		t.Fatalf("notes = %+v, want one note %d", notes, note.ID)
	}

	empty, err := st.ListNotesForSession(otherSession.ID + 9999)
	if err != nil {
		t.Fatalf("ListNotesForSession empty: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty notes = %+v, want none", empty)
	}
}
