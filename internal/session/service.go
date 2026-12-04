package session

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/Lc9real/Taketori/internal/auth"
)

var (
	ErrNoAccess        = errors.New("access denied")
	ErrSessionInactive = errors.New("session is not in progress")
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		Repo: repo,
	}
}

func (s *Service) startSession(ctx context.Context, user auth.UserContext) (SessionCreationResponse, error) {
	randomNum := rand.IntN(100_000_000)

	sessionId, err := s.Repo.CreateSessionWithFirstTrial(ctx, user.Id, randomNum)
	if err != nil {
		return SessionCreationResponse{}, err
	}

	sess, err := s.Repo.GetSessionById(ctx, sessionId)
	if err != nil {
		return SessionCreationResponse{}, err
	}

	return SessionCreationResponse{
		SessionId: sess.Id,
		Number:    randomNum,
	}, nil
}

func (s *Service) finishTrialCreateNext(ctx context.Context, req FinishTrialRequest, user auth.UserContext) (FinishTrialResponse, error) {
	sess, err := s.Repo.GetSessionById(ctx, req.SessionId)
	if err != nil {
		return FinishTrialResponse{}, err
	}
	if sess.UserId != user.Id {
		return FinishTrialResponse{}, ErrNoAccess
	}
	if sess.Trials[0].Id == 0 {
		return FinishTrialResponse{}, fmt.Errorf("trial 0 does not exist")
	}
	if sess.Status != "in_progress" {
		return FinishTrialResponse{}, ErrSessionInactive
	}
	matching := countMatchingDigits(sess.Trials[0].PresentedNumber, req.RecalledNumber)
	var randomNum int = rand.IntN(100_000_000)
	err = s.Repo.FinishTrialAndCreateNext(
		ctx,
		sess.Trials[0].Id,
		req.SessionId,
		req.LearningTimeMs,
		req.RecalledNumber,
		matching,
		req.RecallTimeMs,
		randomNum,
	)
	if err != nil {
		return FinishTrialResponse{}, err
	}
	return FinishTrialResponse{Number: randomNum}, nil
}

func (s *Service) finishSession(ctx context.Context, req FinishSessionRequest, user auth.UserContext) (FinishSessionResponse, error) {
	sess, err := s.Repo.GetSessionById(ctx, req.SessionId)
	if err != nil {
		return FinishSessionResponse{}, err
	}
	if sess.UserId != user.Id {
		return FinishSessionResponse{}, ErrNoAccess
	}
	if sess.Trials[1].Id == 0 {
		return FinishSessionResponse{}, fmt.Errorf("trial 1 does not exist")
	}
	if sess.Status != "in_progress" {
		return FinishSessionResponse{}, ErrSessionInactive
	}
	matching := countMatchingDigits(sess.Trials[1].PresentedNumber, req.RecalledNumber)
	err = s.Repo.FinishTrialAndFinalizeSession(
		ctx,
		sess.Trials[1].Id,
		req.SessionId,
		req.LearningTimeMs,
		req.RecalledNumber,
		matching,
		req.RecallTimeMs,
	)
	if err != nil {
		return FinishSessionResponse{}, err
	}
	sess, err = s.Repo.GetSessionById(ctx, req.SessionId)
	if err != nil {
		return FinishSessionResponse{}, err
	}
	return FinishSessionResponse{
		SessionId: sess.Id,
		Status:    sess.Status,
		Trials:    sess.Trials,
	}, nil
}

func (s *Service) getSessions(ctx context.Context, req GetSessionsRequest, user auth.UserContext) (GetSessionsResponse, error) {
	if req.UserId == 0 {
		req.UserId = user.Id
	}
	if !user.IsAdmin() && req.UserId != user.Id {
		return GetSessionsResponse{}, ErrNoAccess
	}

	sess, err := s.Repo.GetSessionsByUser(ctx, req.UserId)
	if err != nil {
		return GetSessionsResponse{}, err
	}
	return GetSessionsResponse{Sessions: sess}, nil
}

func (s *Service) getSession(ctx context.Context, req GetSessionRequest, user auth.UserContext) (GetSessionResponse, error) {
	// TODO: same as getSessions
	sess, err := s.Repo.GetSessionById(ctx, req.SessionId)
	if err != nil {
		return GetSessionResponse{}, err
	}
	if !user.IsAdmin() && sess.UserId != user.Id {
		return GetSessionResponse{}, ErrNoAccess
	}
	return GetSessionResponse{Session: *sess}, nil
}

func countMatchingDigits(num1, num2 int) int {
	matches := 0

	// Loop exactly 8 times to account for leading zeros
	for i := 0; i < 8; i++ {
		// Extract the rightmost digit of both numbers
		num1Digit := num1 % 10
		num2Digit := num2 % 10

		if num1Digit == num2Digit {
			matches++
		}

		// Chop off the rightmost digit for the next iteration
		num1 /= 10
		num2 /= 10
	}

	return matches
}
