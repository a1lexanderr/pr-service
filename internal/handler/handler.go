package handler

import (
	"encoding/json"
	"net/http"

	"github.com/a1lexanderr/pr-service/internal/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	service *usecase.Service
}

func NewHandler(service *usecase.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) InitRoutes() *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.URLFormat)

	r.Post("/team/add", h.addTeam)
	r.Get("/team/get", h.getTeam)

	r.Post("/users/setIsActive", h.setUserActive)
	r.Get("/users/getReview", h.getUserReviews)

	r.Post("/pullRequest/create", h.createPR)
	r.Post("/pullRequest/merge", h.mergePR)
	r.Post("/pullRequest/reassign", h.reassignReviewer)

	r.Get("/stats", h.getStats)

	r.Post("/team/mass-deactivate", h.massDeactivate)

	return r
}

func (h *Handler) respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func (h *Handler) respondError(w http.ResponseWriter, status int, message string) {
	var code string

	switch message {
	case "cannot change reviewers for merged PR":
		code = "PR_MERGED"
	case "reviewer not found in this PR":
		code = "NOT_ASSIGNED"
	case "no other candidates available for replacement":
		code = "NO_CANDIDATE"
	case "pr already merged":
		code = "PR_MERGED"
	default:
		if status == http.StatusNotFound {
			code = "NOT_FOUND"
		} else if status == http.StatusConflict {
			code = "PR_EXISTS"
		} else {
			code = "INTERNAL_ERROR"
		}
	}

	resp := map[string]interface{}{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	}
	h.respondJSON(w, status, resp)
}
