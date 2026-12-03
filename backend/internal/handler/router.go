package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/mhdfadlyhasan/study-companion/internal/auth"
	"github.com/mhdfadlyhasan/study-companion/internal/store"
	"github.com/mhdfadlyhasan/study-companion/internal/ws"
)

type handler struct {
	store     *store.Store
	jwtSecret string
	hub       *ws.Hub
}

// New returns the root HTTP router. It wires up middleware and mounts all
// feature routes. Feature routes are added incrementally as they are built.
func New(st *store.Store, jwtSecret string) http.Handler {
	h := &handler{store: st, jwtSecret: jwtSecret, hub: ws.NewHub()}

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/login", h.login)

		r.Get("/sessions/{id}/ws", h.sessionWebSocket)

		r.Group(func(r chi.Router) {
			r.Use(auth.Authenticate(jwtSecret))
			r.Get("/me", h.me)

			r.Route("/classes", func(r chi.Router) {
				r.With(auth.RequireRole(auth.RoleTeacher)).Post("/", h.createClass)
				r.With(auth.RequireRole(auth.RoleTeacher, auth.RoleStudent)).Get("/", h.listClasses)
				r.With(auth.RequireRole(auth.RoleStudent)).Post("/join", h.joinClass)
				r.Get("/{id}", h.getClass)
				r.Route("/{id}/sessions", func(r chi.Router) {
					r.With(auth.RequireRole(auth.RoleTeacher)).Post("/", h.createSession)
					r.With(auth.RequireRole(auth.RoleTeacher, auth.RoleStudent)).Get("/", h.listSessions)
				})
			})

			r.Route("/sessions", func(r chi.Router) {
				r.Get("/{id}", h.getSession)
				r.With(auth.RequireRole(auth.RoleTeacher)).Post("/{id}/start", h.startSession)
				r.With(auth.RequireRole(auth.RoleTeacher)).Post("/{id}/end", h.endSession)
				r.With(auth.RequireRole(auth.RoleTeacher)).Post("/{id}/notes", h.createNote)
				r.With(auth.RequireRole(auth.RoleTeacher, auth.RoleStudent)).Get("/{id}/notes", h.listNotes)
			})

			r.Route("/admin", func(r chi.Router) {
				r.Use(auth.RequireRole(auth.RoleSuperAdmin, auth.RoleAdmin))
				r.Get("/users", h.listUsers)
				r.Post("/users", h.createUser)
				r.Patch("/users/{id}", h.updateUser)
				r.Post("/users/{id}/password", h.resetUserPassword)
				r.Delete("/users/{id}", h.deleteUser)
			})
		})
	})

	return r
}
