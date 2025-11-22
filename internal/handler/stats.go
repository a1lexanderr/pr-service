package handler

import (
	"net/http"
)

func (h *Handler) getStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetReviewStats(r.Context())
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	type StatDTO struct {
		UserID   string `json:"user_id"`
		Username string `json:"username"`
		Count    int    `json:"review_count"`
	}

	response := make([]StatDTO, len(stats))
	for i, s := range stats {
		response[i] = StatDTO{
			UserID:   s.UserID,
			Username: s.Username,
			Count:    s.ReviewCount,
		}
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"stats": response,
	})
}
