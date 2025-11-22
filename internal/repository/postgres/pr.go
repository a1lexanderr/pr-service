package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/a1lexanderr/pr-service/internal/entity"
	"github.com/a1lexanderr/pr-service/internal/usecase"
)

type PRRepo struct {
	pool *pgxpool.Pool
}

func NewPRRepo(pool *pgxpool.Pool) *PRRepo {
	return &PRRepo{pool: pool}
}

var _ usecase.PRRepo = (*PRRepo)(nil)

func (r *PRRepo) Create(ctx context.Context, pr entity.PullRequest) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin tx: %w", err)
	}

	defer tx.Rollback(ctx)

	queryPR := `
		INSERT INTO pull_requests (id, title, author_id, status, created_at) 
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err = tx.Exec(ctx, queryPR, pr.ID, pr.Title, pr.AuthorID, pr.Status, pr.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert pr: %w", err)
	}

	queryReviewer := `INSERT INTO pr_reviewers (pr_id, user_id) VALUES ($1, $2)`
	for _, reviewer := range pr.Reviewers {
		_, err := tx.Exec(ctx, queryReviewer, pr.ID, reviewer.ID)
		if err != nil {
			return fmt.Errorf("failed to insert reviewer %s: %w", reviewer.ID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit tx: %w", err)
	}

	return nil
}

func (r *PRRepo) GetByID(ctx context.Context, id string) (entity.PullRequest, error) {
	queryPR := `
		SELECT id, title, author_id, status, created_at 
		FROM pull_requests 
		WHERE id = $1
	`
	var pr entity.PullRequest
	err := r.pool.QueryRow(ctx, queryPR, id).Scan(
		&pr.ID, &pr.Title, &pr.AuthorID, &pr.Status, &pr.CreatedAt,
	)
	if err != nil {
		return entity.PullRequest{}, fmt.Errorf("failed to get pr: %w", err)
	}

	queryReviewers := `
		SELECT u.id, u.username, u.is_active, u.team_id
		FROM pr_reviewers prr
		JOIN users u ON prr.user_id = u.id
		WHERE prr.pr_id = $1
	`
	rows, err := r.pool.Query(ctx, queryReviewers, id)
	if err != nil {
		return entity.PullRequest{}, fmt.Errorf("failed to get reviewers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var u entity.User
		if err := rows.Scan(&u.ID, &u.Username, &u.IsActive, &u.TeamID); err != nil {
			return entity.PullRequest{}, err
		}
		pr.Reviewers = append(pr.Reviewers, u)
	}

	return pr, nil
}

func (r *PRRepo) Update(ctx context.Context, pr entity.PullRequest) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		"UPDATE pull_requests SET status=$1, merged_at=$2 WHERE id=$3",
		pr.Status, pr.MergedAt, pr.ID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "DELETE FROM pr_reviewers WHERE pr_id=$1", pr.ID)
	if err != nil {
		return err
	}

	for _, rev := range pr.Reviewers {
		_, err = tx.Exec(ctx, "INSERT INTO pr_reviewers (pr_id, user_id) VALUES ($1, $2)", pr.ID, rev.ID)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *PRRepo) GetByReviewerID(ctx context.Context, reviewerID string) ([]entity.PullRequest, error) {
	query := `SELECT pr_id FROM pr_reviewers WHERE user_id = $1`

	rows, err := r.pool.Query(ctx, query, reviewerID)
	if err != nil {
		return nil, fmt.Errorf("failed to query pr ids: %w", err)
	}
	defer rows.Close()

	var prIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to scan pr id: %w", err)
		}
		prIDs = append(prIDs, id)
	}

	var prs []entity.PullRequest
	for _, id := range prIDs {
		pr, err := r.GetByID(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch details for pr %s: %w", id, err)
		}
		prs = append(prs, pr)
	}

	return prs, nil
}

func (r *PRRepo) GetOpenByReviewerIDs(ctx context.Context, reviewerIDs []string) ([]entity.PullRequest, error) {
	query := `
		SELECT DISTINCT pr_id 
		FROM pr_reviewers 
		JOIN pull_requests pr ON pr.id = pr_reviewers.pr_id
		WHERE pr_reviewers.user_id = ANY($1) AND pr.status = 'OPEN'
	`

	rows, err := r.pool.Query(ctx, query, reviewerIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to scan pr id: %w", err)
		}
		prIDs = append(prIDs, id)
	}

	if len(prIDs) == 0 {
		return nil, nil
	}

	return r.getByIDs(ctx, prIDs)
}

func (r *PRRepo) getByIDs(ctx context.Context, ids []string) ([]entity.PullRequest, error) {
	var res []entity.PullRequest
	for _, id := range ids {
		pr, err := r.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		res = append(res, pr)
	}
	return res, nil
}

func (r *PRRepo) UpdateReviewersBatch(ctx context.Context, replacements map[string][]entity.User) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	delQuery := `DELETE FROM pr_reviewers WHERE pr_id = $1`
	insQuery := `INSERT INTO pr_reviewers (pr_id, user_id) VALUES ($1, $2)`

	for prID, reviewers := range replacements {
		if _, err := tx.Exec(ctx, delQuery, prID); err != nil {
			return err
		}
		for _, u := range reviewers {
			if _, err := tx.Exec(ctx, insQuery, prID, u.ID); err != nil {
				return err
			}
		}
	}

	return tx.Commit(ctx)
}
