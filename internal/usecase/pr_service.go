package usecase

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/a1lexanderr/pr-service/internal/entity"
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

func (s *Service) CreatePR(ctx context.Context, id string, title string, authorID string) (entity.PullRequest, error) {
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
		ID:        id,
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

func (s *Service) ResetReviewer(ctx context.Context, prID string, oldReviewerID string) (entity.PullRequest, entity.User, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return entity.PullRequest{}, entity.User{}, fmt.Errorf("pr not found: %w", err)
	}

	if pr.Status == entity.PRStatusMerged {
		return entity.PullRequest{}, entity.User{}, errors.New("cannot change reviewers for merged PR")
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
		return entity.PullRequest{}, entity.User{}, errors.New("reviewer not found in this PR")
	}

	candidates, err := s.userRepo.GetActiveByTeamID(ctx, oldReviewer.TeamID)
	if err != nil {
		return entity.PullRequest{}, entity.User{}, err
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
		return entity.PullRequest{}, entity.User{}, errors.New("no other candidates available for replacement")
	}

	newReviewer := pickRandomReviewers(validCandidates, 1)[0]

	pr.Reviewers[reviewerIndex] = newReviewer

	if err := s.prRepo.Update(ctx, pr); err != nil {
		return entity.PullRequest{}, entity.User{}, fmt.Errorf("failed to update pr: %w", err)
	}

	return pr, newReviewer, nil
}

func (s *Service) MergePR(ctx context.Context, prID string) (entity.PullRequest, error) {
	pr, err := s.prRepo.GetByID(ctx, prID)
	if err != nil {
		return entity.PullRequest{}, err
	}

	if pr.Status == entity.PRStatusMerged {
		return pr, nil
	}

	pr.Status = entity.PRStatusMerged
	now := time.Now()
	pr.MergedAt = &now

	if err := s.prRepo.Update(ctx, pr); err != nil {
		return entity.PullRequest{}, err
	}
	return pr, nil
}

func (s *Service) GetPRsByReviewer(ctx context.Context, reviewerID string) ([]entity.PullRequest, error) {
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

func (s *Service) CreateTeam(ctx context.Context, teamID string, name string, members []entity.User) (entity.Team, error) {
	team := entity.Team{
		ID:   teamID,
		Name: name,
	}

	if err := s.teamRepo.Create(ctx, team); err != nil {
		return entity.Team{}, fmt.Errorf("failed to create team: %w", err)
	}

	for _, member := range members {
		member.TeamID = team.ID

		if err := s.userRepo.Create(ctx, member); err != nil {
			return entity.Team{}, fmt.Errorf("failed to create member %s: %w", member.Username, err)
		}
	}

	return team, nil
}

func (s *Service) CreateUser(ctx context.Context, id string, username string, teamID string) (entity.User, error) {
	user := entity.User{
		ID:       id,
		Username: username,
		TeamID:   teamID,
		IsActive: true,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return entity.User{}, err
	}
	return user, nil
}

func (s *Service) SetUserActive(ctx context.Context, userID string, isActive bool) (entity.User, string, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return entity.User{}, "", fmt.Errorf("user not found: %w", err)
	}

	user.IsActive = isActive

	if err := s.userRepo.Update(ctx, user); err != nil {
		return entity.User{}, "", fmt.Errorf("failed to update user: %w", err)
	}

	team, err := s.teamRepo.GetByID(ctx, user.TeamID)
	if err != nil {
		return user, "", nil
	}

	return user, team.Name, nil
}

func (s *Service) GetTeamFullInfo(ctx context.Context, name string) (entity.Team, []entity.User, error) {
	team, err := s.teamRepo.GetByName(ctx, name)
	if err != nil {
		return entity.Team{}, nil, fmt.Errorf("failed to get team: %w", err)
	}

	members, err := s.userRepo.GetAllByTeamID(ctx, team.ID)
	if err != nil {
		return entity.Team{}, nil, fmt.Errorf("failed to get members: %w", err)
	}

	return team, members, nil
}

func (s *Service) GetTeamByName(ctx context.Context, name string) (entity.Team, error) {
	return s.teamRepo.GetByName(ctx, name)
}

func (s *Service) GetReviewStats(ctx context.Context) ([]entity.ReviewerStat, error) {
	return s.userRepo.GetReviewStats(ctx)
}

func (s *Service) MassDeactivateUser(ctx context.Context, teamID string, userIDs []string) error {
	if err := s.userRepo.DeactivateBatch(ctx, userIDs); err != nil {
		return fmt.Errorf("failed to deactivate users: %w", err)
	}

	affectedPRs, err := s.prRepo.GetOpenByReviewerIDs(ctx, userIDs)
	if err != nil {
		return fmt.Errorf("failed to get affected PRs: %w", err)
	}

	if len(affectedPRs) == 0 {
		return nil
	}

	candidates, err := s.userRepo.GetActiveByTeamID(ctx, teamID)
	if err != nil {
		return fmt.Errorf("failed to get candidates: %w", err)
	}

	replacements := make(map[string][]entity.User)

	for _, pr := range affectedPRs {
		toRemove := make(map[string]bool)
		for _, uid := range userIDs {
			toRemove[uid] = true
		}

		var newReviewers []entity.User
		for _, r := range pr.Reviewers {
			if !toRemove[r.ID] {
				newReviewers = append(newReviewers, r)
			}
		}

		needed := 2 - len(newReviewers)

		if needed > 0 {
			validCandidates := make([]entity.User, 0)
			for _, c := range candidates {
				if c.ID == pr.AuthorID {
					continue
				}
				isAssigned := false
				for _, nr := range newReviewers {
					if nr.ID == c.ID {
						isAssigned = true
						break
					}
				}
				if isAssigned {
					continue
				}

				validCandidates = append(validCandidates, c)
			}

			added := pickRandomReviewers(validCandidates, needed)
			newReviewers = append(newReviewers, added...)
		}
		replacements[pr.ID] = newReviewers
	}
	if len(replacements) > 0 {
		if err := s.prRepo.UpdateReviewersBatch(ctx, replacements); err != nil {
			return fmt.Errorf("failed to update reviewers batch: %w", err)
		}
	}

	return nil
}
