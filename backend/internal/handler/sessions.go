package handler

import (
	"errors"
	"net/http"

	"github.com/mhdfadlyhasan/study-companion/internal/auth"
	"github.com/mhdfadlyhasan/study-companion/internal/store"
)

var errForbidden = errors.New("forbidden")

func (h *handler) createSession(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	classID, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid class id")
		return
	}

	class, err := h.store.GetClass(classID)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "class not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load class")
		return
	}
	if class.TeacherID != actor.id {
		writeError(w, http.StatusForbidden, "not allowed to manage this class")
		return
	}

	session, err := h.store.CreateSession(classID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}

	writeJSON(w, http.StatusCreated, session)
}

func (h *handler) listSessions(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	classID, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid class id")
		return
	}

	if _, err := h.getClassAuthorized(actor, classID); err != nil {
		writeSessionError(w, err)
		return
	}

	sessions, err := h.store.ListSessionsForClass(classID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load sessions")
		return
	}

	writeJSON(w, http.StatusOK, sessions)
}

func (h *handler) getSession(w http.ResponseWriter, r *http.Request) {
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

	writeJSON(w, http.StatusOK, session)
}

func (h *handler) startSession(w http.ResponseWriter, r *http.Request) {
	h.transitionSession(w, r, "start")
}

func (h *handler) endSession(w http.ResponseWriter, r *http.Request) {
	h.transitionSession(w, r, "end")
}

func (h *handler) transitionSession(w http.ResponseWriter, r *http.Request, action string) {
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

	var updated *store.Session
	if action == "start" {
		updated, err = h.store.StartSession(sessionID)
	} else {
		updated, err = h.store.EndSession(sessionID)
	}
	if errors.Is(err, store.ErrInvalidTransition) {
		writeError(w, http.StatusConflict, "invalid session transition")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update session")
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

// getClassAuthorized returns the class when the actor may view it. It returns
// store.ErrNotFound for a missing class and errForbidden when the actor is not
// the owner or a member.
func (h *handler) getClassAuthorized(actor actorIdentity, classID int64) (*store.Class, error) {
	class, err := h.store.GetClass(classID)
	if err != nil {
		return nil, err
	}
	if class.TeacherID == actor.id {
		return class, nil
	}
	if actor.role == auth.RoleStudent {
		member, err := h.store.IsClassMember(classID, actor.id)
		if err != nil {
			return nil, err
		}
		if member {
			return class, nil
		}
	}
	return nil, errForbidden
}

func writeSessionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "class not found")
	case errors.Is(err, errForbidden):
		writeError(w, http.StatusForbidden, "not allowed to view this class")
	default:
		writeError(w, http.StatusInternalServerError, "could not load class")
	}
}
