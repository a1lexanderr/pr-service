package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/a1lexanderr/pr-service/internal/entity"
	"github.com/a1lexanderr/pr-service/internal/usecase"
)

type TeamRepo struct {
	pool *pgxpool.Pool
}

func NewTeamRepo(pool *pgxpool.Pool) *TeamRepo {
	return &TeamRepo{pool: pool}
}

var _ usecase.TeamRepo = (*TeamRepo)(nil)

func (r *TeamRepo) Create(ctx context.Context, team entity.Team) error {
	query := `INSERT INTO teams (id, name) VALUES ($1, $2)`
	_, err := r.pool.Exec(ctx, query, team.ID, team.Name)
	if err != nil {
		return fmt.Errorf("failed to insert team: %w", err)
	}
	return nil
}

func (r *TeamRepo) GetByID(ctx context.Context, id string) (entity.Team, error) {
	query := `SELECT id, name FROM teams WHERE id = $1`

	var t entity.Team
	err := r.pool.QueryRow(ctx, query, id).Scan(&t.ID, &t.Name)
	if err != nil {
		return entity.Team{}, fmt.Errorf("failed to get team: %w", err)
	}
	return t, nil
}

func (r *TeamRepo) GetByName(ctx context.Context, name string) (entity.Team, error) {
	query := `SELECT id, name FROM teams WHERE name = $1`
	var t entity.Team
	err := r.pool.QueryRow(ctx, query, name).Scan(&t.ID, &t.Name)
	if err != nil {
		return entity.Team{}, fmt.Errorf("team not found: %w", err)
	}
	return t, nil
}
