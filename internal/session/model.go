package session

import "time"

type Trial struct {
	Id              int64
	SessionId       int64
	TrialNumber     int
	PresentedNumber int
	LearningTimeMs  *int64
	RecalledNumber  *int
	CorrectDigits   *int
	RecallTimeMs    *int64
}

type Session struct {
	Id          int64
	UserId      int64
	StartedAt   time.Time
	CompletedAt *time.Time
	Trials      [2]Trial
	Status      string
}

type SessionCreationResponse struct {
	SessionId int64
	Number    int
}

type FinishTrialRequest struct {
	SessionId      int64 `json:"session_id"`
	LearningTimeMs int64 `json:"learning_time_ms"`
	RecalledNumber int   `json:"recalled_number"`
	RecallTimeMs   int64 `json:"recall_time_ms"`
}

type FinishTrialResponse struct {
	Number int
}

type FinishSessionRequest struct {
	SessionId      int64 `json:"session_id"`
	LearningTimeMs int64 `json:"learning_time_ms"`
	RecalledNumber int   `json:"recalled_number"`
	RecallTimeMs   int64 `json:"recall_time_ms"`
}

type FinishSessionResponse struct {
	SessionId int64
	Status    string
	Trials    [2]Trial
}

type GetSessionsRequest struct {
	UserId int64 `json:"user_id"`
}

type GetSessionsResponse struct {
	Sessions []Session
}

type GetSessionRequest struct {
	SessionId int64 `json:"session_id"`
}

type GetSessionResponse struct {
	Session Session
}
