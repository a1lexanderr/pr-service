package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const baseURL = "http://127.0.0.1:8080"

type TeamRequest struct {
	TeamName string        `json:"team_name"`
	Members  []UserRequest `json:"members"`
}

type UserRequest struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	IsActive bool   `json:"is_active"`
}

type CreatePRRequest struct {
	PRID     string `json:"pull_request_id"`
	Name     string `json:"pull_request_name"`
	AuthorID string `json:"author_id"`
}

type MergePRRequest struct {
	PRID string `json:"pull_request_id"`
}

type PRResponseWrapper struct {
	PR PRDetail `json:"pr"`
}

type PRDetail struct {
	ID        string   `json:"pull_request_id"`
	Status    string   `json:"status"`
	Reviewers []string `json:"assigned_reviewers"`
	MergedAt  *string  `json:"mergedAt"`
}

func TestE2E_FullFlow(t *testing.T) {
	client := &http.Client{Timeout: 5 * time.Second}
	if !isServerUp(client) {
		t.Skip("⚠️ Server is not running on localhost:8080. Skipping E2E test.")
	}

	runID := uuid.New().String()[:8]
	teamName := fmt.Sprintf("E2E-Team-%s", runID)

	uAuthor := "u-auth-" + runID
	uRev1 := "u-rev1-" + runID
	uRev2 := "u-rev2-" + runID
	uRev3 := "u-rev3-" + runID

	prID := "pr-" + runID

	t.Log("Step 1: Creating Team and Users")
	createTeamPayload := TeamRequest{
		TeamName: teamName,
		Members: []UserRequest{
			{UserID: uAuthor, Username: "Author", IsActive: true},
			{UserID: uRev1, Username: "Reviewer1", IsActive: true},
			{UserID: uRev2, Username: "Reviewer2", IsActive: true},
			{UserID: uRev3, Username: "Reviewer3", IsActive: true},
		},
	}
	sendRequest(t, client, "POST", "/team/add", createTeamPayload, 201)

	t.Log("Step 2: Creating Pull Request")
	createPRPayload := CreatePRRequest{
		PRID:     prID,
		Name:     "Feature E2E",
		AuthorID: uAuthor,
	}
	respBody := sendRequest(t, client, "POST", "/pullRequest/create", createPRPayload, 201)

	var prResp PRResponseWrapper
	err := json.Unmarshal(respBody, &prResp)
	require.NoError(t, err)

	assert.Equal(t, prID, prResp.PR.ID)
	assert.Equal(t, "OPEN", prResp.PR.Status)
	assert.Len(t, prResp.PR.Reviewers, 2, "Must assign exactly 2 reviewers")
	assert.NotContains(t, prResp.PR.Reviewers, uAuthor, "Author cannot be a reviewer")

	t.Log("Step 3: Merging Pull Request")
	mergePayload := MergePRRequest{PRID: prID}
	respBody = sendRequest(t, client, "POST", "/pullRequest/merge", mergePayload, 200)

	err = json.Unmarshal(respBody, &prResp)
	require.NoError(t, err)

	assert.Equal(t, "MERGED", prResp.PR.Status)
	assert.NotNil(t, prResp.PR.MergedAt, "MergedAt timestamp should be present")

	t.Log("✅ E2E Scenario Passed Successfully!")
}

func isServerUp(client *http.Client) bool {
	_, err := client.Get(baseURL + "/stats")
	return err == nil
}

func sendRequest(t *testing.T, client *http.Client, method, endpoint string, body interface{}, expectedStatus int) []byte {
	var reqBody []byte
	var err error

	if body != nil {
		reqBody, err = json.Marshal(body)
		require.NoError(t, err)
	}

	req, err := http.NewRequest(method, baseURL+endpoint, bytes.NewBuffer(reqBody))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	require.NoError(t, err, "Failed to send request to %s", endpoint)
	defer resp.Body.Close()

	require.Equal(t, expectedStatus, resp.StatusCode, "Endpoint %s returned wrong status", endpoint)

	var respBuffer bytes.Buffer
	respBuffer.ReadFrom(resp.Body)
	return respBuffer.Bytes()
}
