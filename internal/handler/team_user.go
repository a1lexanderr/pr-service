package handler

import (
	"encoding/json"
	"net/http"

	"github.com/a1lexanderr/pr-service/internal/entity"
	"github.com/google/uuid"
)

func (h *Handler) addTeam(w http.ResponseWriter, r *http.Request) {
	type MemberDTO struct {
		UserID   string `json:"user_id"`
		Username string `json:"username"`
		IsActive bool   `json:"is_active"`
	}
	type ReqBody struct {
		TeamName string      `json:"team_name"`
		Members  []MemberDTO `json:"members"`
	}

	var req ReqBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid json")
		return
	}

	users := make([]entity.User, len(req.Members))
	for i, m := range req.Members {
		users[i] = entity.User{
			ID:       m.UserID,
			Username: m.Username,
			IsActive: m.IsActive,
		}
	}

	teamID := uuid.New().String()

	team, err := h.service.CreateTeam(r.Context(), teamID, req.TeamName, users)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respMembers := make([]MemberDTO, len(users))
	for i, u := range users {
		respMembers[i] = MemberDTO{
			UserID:   u.ID,
			Username: u.Username,
			IsActive: u.IsActive,
		}
	}

	response := map[string]interface{}{
		"team": map[string]interface{}{
			"team_name": team.Name,
			"members":   respMembers,
		},
	}

	h.respondJSON(w, http.StatusCreated, response)
}

func (h *Handler) setUserActive(w http.ResponseWriter, r *http.Request) {
	type ReqBody struct {
		UserID   string `json:"user_id"`
		IsActive bool   `json:"is_active"`
	}
	var req ReqBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid json")
		return
	}

	user, teamName, err := h.service.SetUserActive(r.Context(), req.UserID, req.IsActive)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := map[string]interface{}{
		"user": map[string]interface{}{
			"user_id":   user.ID,
			"username":  user.Username,
			"is_active": user.IsActive,
			"team_name": teamName,
		},
	}
	h.respondJSON(w, http.StatusOK, response)
}

func (h *Handler) getUserReviews(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		h.respondError(w, http.StatusBadRequest, "missing user_id parameter")
		return
	}

	prs, err := h.service.GetPRsByReviewer(r.Context(), userID)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	prDtos := make([]map[string]interface{}, 0, len(prs))
	for _, pr := range prs {
		prDtos = append(prDtos, map[string]interface{}{
			"pull_request_id":   pr.ID,
			"pull_request_name": pr.Title,
			"author_id":         pr.AuthorID,
			"status":            pr.Status,
		})
	}

	response := map[string]interface{}{
		"user_id":       userID,
		"pull_requests": prDtos,
	}

	h.respondJSON(w, http.StatusOK, response)
}

func (h *Handler) getTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		h.respondError(w, http.StatusBadRequest, "missing team_name")
		return
	}

	team, members, err := h.service.GetTeamFullInfo(r.Context(), teamName)
	if err != nil {
		h.respondError(w, http.StatusNotFound, err.Error())
		return
	}

	memberDtos := make([]map[string]interface{}, len(members))
	for i, m := range members {
		memberDtos[i] = map[string]interface{}{
			"user_id":   m.ID,
			"username":  m.Username,
			"is_active": m.IsActive,
		}
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"team_name": team.Name,
		"members":   memberDtos,
	})
}

func (h *Handler) massDeactivate(w http.ResponseWriter, r *http.Request) {
	type reqBody struct {
		TeamID  string   `json:"team_id"`
		UserIDs []string `json:"user_ids"`
	}

	var req reqBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid json")
		return
	}

	err := h.service.MassDeactivateUser(r.Context(), req.TeamID, req.UserIDs)
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
