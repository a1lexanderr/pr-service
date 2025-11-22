package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/a1lexanderr/pr-service/internal/entity"
	"github.com/a1lexanderr/pr-service/internal/usecase"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

var _ usecase.UserRepo = (*UserRepo)(nil)

func (r *UserRepo) GetActiveByTeamID(ctx context.Context, teamID string) ([]entity.User, error) {
	query := `
		SELECT id, username, is_active, team_id 
		FROM users 
		WHERE team_id = $1 AND is_active = true
	`

	rows, err := r.pool.Query(ctx, query, teamID)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}

	defer rows.Close()

	var users []entity.User

	for rows.Next() {
		var u entity.User
		err := rows.Scan(&u.ID, &u.Username, &u.IsActive, &u.TeamID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return users, nil
}

func (r *UserRepo) Create(ctx context.Context, user entity.User) error {
	query := `INSERT INTO users (id, username, is_active, team_id) VALUES ($1, $2, $3, $4)`
	_, err := r.pool.Exec(ctx, query, user.ID, user.Username, user.IsActive, user.TeamID)
	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}
	return nil
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (entity.User, error) {
	query := `
		SELECT id, username, is_active, team_id 
		FROM users 
		WHERE id = $1
	`

	var u entity.User
	err := r.pool.QueryRow(ctx, query, id).Scan(&u.ID, &u.Username, &u.IsActive, &u.TeamID)
	if err != nil {
		return entity.User{}, fmt.Errorf("failed to get user: %w", err)
	}

	return u, nil
}

func (r *UserRepo) Update(ctx context.Context, user entity.User) error {
	query := `UPDATE users SET is_active = $1 WHERE id = $2`

	commandTag, err := r.pool.Exec(ctx, query, user.IsActive, user.ID)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("user not found or no changes made")
	}

	return nil
}

func (r *UserRepo) GetAllByTeamID(ctx context.Context, teamID string) ([]entity.User, error) {
	query := `
		SELECT id, username, is_active, team_id
		FROM users
		WHERE team_id = $1
	
	`
	rows, err := r.pool.Query(ctx, query, teamID)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}

	defer rows.Close()

	var users []entity.User

	for rows.Next() {
		var u entity.User
		err := rows.Scan(&u.ID, &u.Username, &u.IsActive, &u.TeamID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return users, nil
}

func (r *UserRepo) GetReviewStats(ctx context.Context) ([]entity.ReviewerStat, error) {
	query := `
		SELECT u.id, u.username, COUNT(pr.pr_id) as review_count
		FROM users u
		LEFT JOIN pr_reviewers pr ON u.id = pr.user_id
		GROUP BY u.id, u.username
		ORDER BY review_count DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query stats: %w", err)
	}
	defer rows.Close()

	var stats []entity.ReviewerStat

	for rows.Next() {
		var s entity.ReviewerStat
		if err := rows.Scan(&s.UserID, &s.Username, &s.ReviewCount); err != nil {
			return nil, fmt.Errorf("failed to scan stat: %w", err)
		}
		stats = append(stats, s)
	}

	return stats, nil
}

func (r *UserRepo) DeactivateBatch(ctx context.Context, ids []string) error {
	query := `UPDATE users SET is_active = false WHERE id = ANY($1)`
	_, err := r.pool.Exec(ctx, query, ids)
	return err
}
