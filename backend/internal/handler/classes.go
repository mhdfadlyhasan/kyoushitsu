package handler

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"

	"github.com/mhdfadlyhasan/study-companion/internal/auth"
	"github.com/mhdfadlyhasan/study-companion/internal/store"
)

const (
	joinCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	joinCodeLength   = 6
	maxJoinCodeTries = 5
)

type createClassRequest struct {
	Name string `json:"name"`
}

type joinClassRequest struct {
	Code string `json:"code"`
}

type classDetailResponse struct {
	Class   *store.Class         `json:"class"`
	Members []*store.ClassMember `json:"members,omitempty"`
}

func (h *handler) createClass(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createClassRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	for attempt := 0; attempt < maxJoinCodeTries; attempt++ {
		code, err := generateJoinCode()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not create class")
			return
		}

		class, err := h.store.CreateClass(actor.id, name, code)
		if errors.Is(err, store.ErrDuplicateJoinCode) {
			continue
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not create class")
			return
		}

		writeJSON(w, http.StatusCreated, classDetailResponse{Class: class})
		return
	}

	writeError(w, http.StatusInternalServerError, "could not generate a join code")
}

func (h *handler) listClasses(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var (
		classes []*store.Class
		err     error
	)
	switch actor.role {
	case auth.RoleTeacher:
		classes, err = h.store.ListClassesForTeacher(actor.id)
	case auth.RoleStudent:
		classes, err = h.store.ListClassesForStudent(actor.id)
	default:
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load classes")
		return
	}

	writeJSON(w, http.StatusOK, classes)
}

func (h *handler) joinClass(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req joinClassRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	code := store.NormalizeJoinCode(req.Code)
	if code == "" {
		writeError(w, http.StatusBadRequest, "join code is required")
		return
	}

	class, err := h.store.JoinClassByCode(code, actor.id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "invalid join code")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not join class")
		return
	}

	writeJSON(w, http.StatusOK, classDetailResponse{Class: class})
}

func (h *handler) getClass(w http.ResponseWriter, r *http.Request) {
	actor, ok := actorFromRequest(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, ok := pathID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid class id")
		return
	}

	class, err := h.store.GetClass(id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "class not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load class")
		return
	}

	if class.TeacherID == actor.id {
		members, err := h.store.ListClassMembers(id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load class members")
			return
		}
		writeJSON(w, http.StatusOK, classDetailResponse{Class: class, Members: members})
		return
	}

	if actor.role == auth.RoleStudent {
		member, err := h.store.IsClassMember(id, actor.id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not load class")
			return
		}
		if member {
			writeJSON(w, http.StatusOK, classDetailResponse{Class: class})
			return
		}
	}

	writeError(w, http.StatusForbidden, "not allowed to view this class")
}

func generateJoinCode() (string, error) {
	max := big.NewInt(int64(len(joinCodeAlphabet)))
	var b strings.Builder
	for i := 0; i < joinCodeLength; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generate join code: %w", err)
		}
		b.WriteByte(joinCodeAlphabet[n.Int64()])
	}
	compact := b.String()
	return compact[:3] + "-" + compact[3:], nil
}
