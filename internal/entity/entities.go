package entity

import (
	"time"

	"github.com/google/uuid"
)

type PRStatus string

const (
	PRStatusOpen   PRStatus = "OPEN"
	PRStatusMerged PRStatus = "MERGED"
)

type Team struct {
	ID   uuid.UUID
	Name string
}

type User struct {
	ID       uuid.UUID
	Username string
	IsActive bool
	TeamID   uuid.UUID
}

type PullRequest struct {
	ID        uuid.UUID
	Title     string
	AuthorID  uuid.UUID
	Status    PRStatus
	Reviewers []User
	CreatedAt time.Time
}
