package usecase

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/a1lexanderr/pr-service/internal/entity"
	"github.com/google/uuid"
)

type Service struct {
	userRepo UserRepo
	teamRepo TeamRepo
	prRepo   PRRepo
}

func NewService(u UserRepo, t TeamRepo, p PRRepo) *Service {
	return &Service{
		userRepo: u,
		teamRepo: t,
		prRepo:   p,
	}
}

func (s *Service) CreatePR(ctx context.Context, title string, authorID uuid.UUID) (entity.PullRequest, error) {
	author, err := s.userRepo.GetByID(ctx, authorID)
	if err != nil {
		return entity.PullRequest{}, fmt.Errorf("author not found: %w", err)
	}

	candidates, err := s.userRepo.GetActiveByTeamID(ctx, author.TeamID)
	if err != nil {
		return entity.PullRequest{}, fmt.Errorf("failed to get team members: %w", err)
	}

	validCandidates := make([]entity.User, 0, len(candidates))
	for _, c := range candidates {
		if c.ID != author.ID {
			validCandidates = append(validCandidates, c)
		}
	}

	reviewers := pickRandomReviewers(validCandidates, 2)

	pr := entity.PullRequest{
		ID:        uuid.New(),
		Title:     title,
		AuthorID:  authorID,
		Status:    entity.PRStatusOpen,
		Reviewers: reviewers,
		CreatedAt: time.Now(),
	}

	if err := s.prRepo.Create(ctx, pr); err != nil {
		return entity.PullRequest{}, fmt.Errorf("failed to create pr: %w", err)
	}

	return pr, nil
}

func (s *Service) ResetReviewer(ctx context.Context, prID uuid.UUID, oldReviewerID uuid.UUID) (entity.PullRequest, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return entity.PullRequest{}, fmt.Errorf("pr not found: %w", err)
	}

	if pr.Status == entity.PRStatusMerged {
		return entity.PullRequest{}, errors.New("cannot change reviewers for merged PR")
	}

	reviewerIndex := -1
	var oldReviewer entity.User
	for i, r := range pr.Reviewers {
		if r.ID == oldReviewerID {
			reviewerIndex = i
			oldReviewer = r
			break
		}
	}
	if reviewerIndex == -1 {
		return entity.PullRequest{}, errors.New("reviewer not found in this PR")
	}

	candidates, err := s.userRepo.GetActiveByTeamID(ctx, oldReviewer.TeamID)
	if err != nil {
		return entity.PullRequest{}, err
	}

	validCandidates := make([]entity.User, 0)
	for _, c := range candidates {
		if c.ID == pr.AuthorID {
			continue
		}

		if c.ID == oldReviewerID {
			continue
		}

		isAlreadyReviewer := false
		for _, currentRev := range pr.Reviewers {
			if currentRev.ID == c.ID {
				isAlreadyReviewer = true
				break
			}
		}
		if isAlreadyReviewer {
			continue
		}

		validCandidates = append(validCandidates, c)
	}

	if len(validCandidates) == 0 {
		return entity.PullRequest{}, errors.New("no other candidates available for replacement")
	}

	newReviewer := pickRandomReviewers(validCandidates, 1)[0]

	pr.Reviewers[reviewerIndex] = newReviewer

	if err := s.prRepo.Update(ctx, pr); err != nil {
		return entity.PullRequest{}, fmt.Errorf("failed to update pr: %w", err)
	}

	return pr, nil
}

func (s *Service) MergePR(ctx context.Context, prID uuid.UUID) (entity.PullRequest, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return entity.PullRequest{}, err
	}

	if pr.Status == entity.PRStatusMerged {
		return pr, nil
	}

	pr.Status = entity.PRStatusMerged

	if err := s.prRepo.Update(ctx, pr); err != nil {
		return entity.PullRequest{}, err
	}

	return pr, nil
}

func (s *Service) GetPRsByReviewer(ctx context.Context, reviewerID uuid.UUID) ([]entity.PullRequest, error) {
	return s.prRepo.GetByReviewerID(ctx, reviewerID)
}

func pickRandomReviewers(users []entity.User, n int) []entity.User {
	if len(users) <= n {
		return users
	}

	shuffled := make([]entity.User, len(users))
	copy(shuffled, users)

	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	return shuffled[:n]
}

func (s *Service) CreateTeam(ctx context.Context, name string) (entity.Team, error) {
	team := entity.Team{
		ID:   uuid.New(),
		Name: name,
	}
	if err := s.teamRepo.Create(ctx, team); err != nil {
		return entity.Team{}, err
	}
	return team, nil
}

func (s *Service) CreateUser(ctx context.Context, username string, teamID uuid.UUID) (entity.User, error) {
	user := entity.User{
		ID:       uuid.New(),
		Username: username,
		TeamID:   teamID,
		IsActive: true,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return entity.User{}, err
	}
	return user, nil
}
