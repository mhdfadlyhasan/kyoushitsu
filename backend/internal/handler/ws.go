package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/websocket"

	"github.com/mhdfadlyhasan/study-companion/internal/auth"
	"github.com/mhdfadlyhasan/study-companion/internal/store"
	"github.com/mhdfadlyhasan/study-companion/internal/ws"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Token auth (query/header) is the security boundary, so any origin is
	// allowed; this keeps the dev proxy and mobile clients working.
	CheckOrigin: func(*http.Request) bool { return true },
}

func (h *handler) sessionWebSocket(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		if scheme, value, ok := strings.Cut(r.Header.Get("Authorization"), " "); ok && strings.EqualFold(scheme, "Bearer") {
			token = value
		}
	}
	if token == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	claims, err := auth.ParseToken(h.jwtSecret, token)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	actorID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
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
	if session.Status != store.SessionStatusLive {
		writeError(w, http.StatusConflict, "session is not live")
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

	role := ""
	switch {
	case class.TeacherID == actorID:
		role = auth.RoleTeacher
	case claims.Role == auth.RoleStudent:
		member, err := h.store.IsClassMember(session.ClassID, actorID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load class")
			return
		}
		if member {
			role = auth.RoleStudent
		}
	}
	if role == "" {
		writeError(w, http.StatusForbidden, "not allowed to join this session")
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := ws.NewClient(conn, sessionID, role)
	client.Run(h.hub)
}
