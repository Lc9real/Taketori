package session

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"

	"github.com/Lc9real/Taketori/internal/identity"
)

var (
	ErrNoAccess        = errors.New("access denied")
	ErrSessionInactive = errors.New("session is not in progress")
	ErrInvalidInput    = errors.New("Invalid Input")
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{
		Repo: repo,
	}
}

func (s *Service) startSession(ctx context.Context, user identity.UserContext) (SessionCreationResponse, error) {
	randomNum := rand.IntN(100_000_000)

	secondNumber := rand.IntN(100_000_000)
	sessionId, err := s.Repo.CreateSessionWithFirstTrial(ctx, user.Id, randomNum, secondNumber)
	if err != nil {
		return SessionCreationResponse{}, err
	}

	sess, err := s.Repo.GetSessionById(ctx, sessionId)
	if err != nil {
		return SessionCreationResponse{}, err
	}

	return SessionCreationResponse{
		SessionId:    sess.Id,
		Number:       randomNum,
		SecondNumber: secondNumber,
	}, nil
}

func (s *Service) finishTrialCreateNext(ctx context.Context, req FinishTrialRequest, user identity.UserContext) (FinishTrialResponse, error) {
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
		slog.Warn("why", "status", sess.Status, "id", sess.Id)
		return FinishTrialResponse{}, ErrSessionInactive
	}

	if req.SessionId <= 0 ||
		req.LearningTimeMs < 0 ||
		req.RecallTimeMs < 0 ||
		req.RecalledNumber < 0 ||
		req.RecalledNumber >= 100_000_000 {
		return FinishTrialResponse{}, ErrInvalidInput
	}
	matching := countMatchingDigits(sess.Trials[0].PresentedNumber, req.RecalledNumber)
	randomNum := sess.Trials[1].PresentedNumber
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

func (s *Service) finishSession(ctx context.Context, req FinishSessionRequest, user identity.UserContext) (FinishSessionResponse, error) {
	sess, err := s.Repo.GetSessionById(ctx, req.SessionId)
	if err != nil {
		return FinishSessionResponse{}, err
	}
	if sess.UserId != user.Id {
		return FinishSessionResponse{}, ErrNoAccess
	}
	if sess.Trials[1].Id == 0 || sess.Trials[0].RecalledNumber == nil {
		return FinishSessionResponse{}, ErrAlreadyProcessed
	}
	if sess.Status != "in_progress" {
		return FinishSessionResponse{}, ErrSessionInactive
	}

	if req.SessionId <= 0 ||
		req.LearningTimeMs < 0 ||
		req.RecallTimeMs < 0 ||
		req.RecalledNumber < 0 ||
		req.RecalledNumber >= 100_000_000 {
		return FinishSessionResponse{}, ErrInvalidInput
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

func (s *Service) getSessions(ctx context.Context, userId int64, user identity.UserContext) (GetSessionsResponse, error) {
	if userId == 0 {
		userId = user.Id
	}
	if !user.IsAdmin() && userId != user.Id {
		return GetSessionsResponse{}, ErrNoAccess
	}

	sess, err := s.Repo.GetSessionsByUser(ctx, userId)
	if err != nil {
		return GetSessionsResponse{}, err
	}
	return GetSessionsResponse{Sessions: sess}, nil
}

func (s *Service) getSession(ctx context.Context, sessionId int64, user identity.UserContext) (GetSessionResponse, error) {
	sess, err := s.Repo.GetSessionById(ctx, sessionId)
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
