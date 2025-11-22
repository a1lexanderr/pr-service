package usecase

import (
	"context"

	"github.com/a1lexanderr/pr-service/internal/entity"
)

type UserRepo interface {
	Create(ctx context.Context, user entity.User) error
	GetByID(ctx context.Context, id string) (entity.User, error)
	GetActiveByTeamID(ctx context.Context, teamID string) ([]entity.User, error)
	GetAllByTeamID(ctx context.Context, teamID string) ([]entity.User, error)
	Update(ctx context.Context, user entity.User) error
	GetReviewStats(ctx context.Context) ([]entity.ReviewerStat, error)
	DeactivateBatch(ctx context.Context, ids []string) error
}

type TeamRepo interface {
	Create(ctx context.Context, team entity.Team) error
	GetByID(ctx context.Context, id string) (entity.Team, error)
	GetByName(ctx context.Context, name string) (entity.Team, error)
}

type PRRepo interface {
	Create(ctx context.Context, pr entity.PullRequest) error
	GetByID(ctx context.Context, id string) (entity.PullRequest, error)
	Update(ctx context.Context, pr entity.PullRequest) error
	GetByReviewerID(ctx context.Context, reviewerID string) ([]entity.PullRequest, error)
	GetOpenByReviewerIDs(ctx context.Context, reviewerIDs []string) ([]entity.PullRequest, error)
	UpdateReviewersBatch(ctx context.Context, replacements map[string][]entity.User) error
}
