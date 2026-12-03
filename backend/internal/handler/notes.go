package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/mhdfadlyhasan/study-companion/internal/auth"
	"github.com/mhdfadlyhasan/study-companion/internal/store"
)

type createNoteRequest struct {
	Body string `json:"body"`
}

type noteMessage struct {
	Type string      `json:"type"`
	Note *store.Note `json:"note"`
}

func (h *handler) createNote(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	sessionID, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}

	var req createNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	body := strings.TrimSpace(req.Body)
	if body == "" {
		writeError(w, http.StatusBadRequest, "note body is required")
		return
	}

	session, err := h.store.GetSession(sessionID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load session")
		return
	}

	class, err := h.store.GetClass(session.ClassID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "class not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load class")
		return
	}
	if class.TeacherID != actor.id {
		writeError(w, http.StatusForbidden, "not allowed to manage this session")
		return
	}

	note, err := h.store.CreateNote(sessionID, actor.id, body)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create note")
		return
	}

	msg, err := json.Marshal(noteMessage{Type: "note", Note: note})
	if err == nil {
		h.hub.Broadcast(sessionID, auth.RoleStudent, msg)
	}

	writeJSON(w, http.StatusCreated, note)
}

func (h *handler) listNotes(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	sessionID, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}

	session, err := h.store.GetSession(sessionID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load session")
		return
	}

	if _, err := h.getClassAuthorized(actor, session.ClassID); err != nil {
		writeSessionError(w, err)
		return
	}

	notes, err := h.store.ListNotesForSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load notes")
		return
	}

	writeJSON(w, http.StatusOK, notes)
}
