package handler

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) createPR(w http.ResponseWriter, r *http.Request) {
	type reqBody struct {
		PRID     string `json:"pull_request_id"`
		Name     string `json:"pull_request_name"`
		AuthorID string `json:"author_id"`
	}

	var req reqBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid json")
		return
	}

	pr, err := h.service.CreatePR(r.Context(), req.PRID, req.Name, req.AuthorID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	reviewerIDs := make([]string, 0, len(pr.Reviewers))
	for _, rev := range pr.Reviewers {
		reviewerIDs = append(reviewerIDs, rev.ID)
	}

	response := map[string]interface{}{
		"pr": map[string]interface{}{
			"pull_request_id":    pr.ID,
			"pull_request_name":  pr.Title,
			"author_id":          pr.AuthorID,
			"status":             pr.Status,
			"assigned_reviewers": reviewerIDs,
		},
	}

	h.respondJSON(w, http.StatusCreated, response)
}

func (h *Handler) mergePR(w http.ResponseWriter, r *http.Request) {
	type reqBody struct {
		PRID string `json:"pull_request_id"`
	}
	var req reqBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid json")
		return
	}

	pr, err := h.service.MergePR(r.Context(), req.PRID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	reviewerIDs := make([]string, 0, len(pr.Reviewers))
	for _, rev := range pr.Reviewers {
		reviewerIDs = append(reviewerIDs, rev.ID)
	}

	response := map[string]interface{}{
		"pr": map[string]interface{}{
			"pull_request_id":    pr.ID,
			"pull_request_name":  pr.Title,
			"author_id":          pr.AuthorID,
			"status":             pr.Status,
			"assigned_reviewers": reviewerIDs,
			"mergedAt":           pr.MergedAt,
		},
	}
	h.respondJSON(w, http.StatusOK, response)
}

func (h *Handler) reassignReviewer(w http.ResponseWriter, r *http.Request) {
	type reqBody struct {
		PRID      string `json:"pull_request_id"`
		OldUserID string `json:"old_user_id"`
	}
	var req reqBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid json")
		return
	}

	pr, newReviewer, err := h.service.ResetReviewer(r.Context(), req.PRID, req.OldUserID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	reviewerIDs := make([]string, 0, len(pr.Reviewers))
	for _, rev := range pr.Reviewers {
		reviewerIDs = append(reviewerIDs, rev.ID)
	}

	response := map[string]interface{}{
		"pr": map[string]interface{}{
			"pull_request_id":    pr.ID,
			"pull_request_name":  pr.Title,
			"author_id":          pr.AuthorID,
			"status":             pr.Status,
			"assigned_reviewers": reviewerIDs,
		},
		"replaced_by": newReviewer.ID,
	}
	h.respondJSON(w, http.StatusOK, response)
}
