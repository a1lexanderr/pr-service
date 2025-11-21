package usecase

import (
	"context"

	"github.com/a1lexanderr/pr-service/internal/entity"
	"github.com/google/uuid"
)

type UserRepo interface {
	Create(ctx context.Context, user entity.User) error
	GetByID(ctx context.Context, id uuid.UUID) (entity.User, error)
	GetActiveByTeamID(ctx context.Context, teamID uuid.UUID) ([]entity.User, error)
}

type TeamRepo interface {
	Create(ctx context.Context, team entity.Team) error
	GetByID(ctx context.Context, id uuid.UUID) (entity.Team, error)
}

type PRRepo interface {
	Create(ctx context.Context, pr entity.PullRequest) error
	GetByID(ctx context.Context, id uuid.UUID) (entity.PullRequest, error)
	Update(ctx context.Context, pr entity.PullRequest) error
	GetByReviewerID(ctx context.Context, reviewerID uuid.UUID) ([]entity.PullRequest, error)
}
