package entity

import (
	"time"
)

type PRStatus string

const (
	PRStatusOpen   PRStatus = "OPEN"
	PRStatusMerged PRStatus = "MERGED"
)

type Team struct {
	ID   string
	Name string
}

type User struct {
	ID       string
	Username string
	IsActive bool
	TeamID   string
}

type PullRequest struct {
	ID        string
	Title     string
	AuthorID  string
	Status    PRStatus
	Reviewers []User
	CreatedAt time.Time
	MergedAt  *time.Time
}

type ReviewerStat struct {
	UserID      string
	Username    string
	ReviewCount int
}
