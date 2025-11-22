package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *Handler) createPR(w http.ResponseWriter, r *http.Request) {
	type request struct {
		Title    string `json:"title"`
		AuthorID string `json:"author_id"`
	}

	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	authorUUID, err := uuid.Parse(req.AuthorID)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid author_id uuid")
		return
	}

	pr, err := h.service.CreatePR(r.Context(), req.Title, authorUUID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusCreated, pr)
}

func (h *Handler) mergePR(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	prID, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid pr id")
		return
	}

	pr, err := h.service.MergePR(r.Context(), prID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, pr)
}

func (h *Handler) resetReviewer(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	prID, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid pr id")
		return
	}

	type request struct {
		OldReviewerID string `json:"old_reviewer_id"`
	}
	var req request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid body")
		return
	}

	oldRevID, err := uuid.Parse(req.OldReviewerID)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid reviewer uuid")
		return
	}

	pr, err := h.service.ResetReviewer(r.Context(), prID, oldRevID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, pr)
}

func (h *Handler) getReviewerPRs(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	revID, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid reviewer id")
		return
	}

	prs, err := h.service.GetPRsByReviewer(r.Context(), revID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, prs)
}
