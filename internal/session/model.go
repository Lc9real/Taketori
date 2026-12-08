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
	SessionId int64 `json:"session_id"`
	Number    int   `json:"number"`
}

type FinishTrialRequest struct {
	SessionId      int64 `json:"session_id"`
	LearningTimeMs int64 `json:"learning_time_ms"`
	RecalledNumber int   `json:"recalled_number"`
	RecallTimeMs   int64 `json:"recall_time_ms"`
}

type FinishTrialResponse struct {
	Number int `json:"number"`
}

type FinishSessionRequest struct {
	SessionId      int64 `json:"session_id"`
	LearningTimeMs int64 `json:"learning_time_ms"`
	RecalledNumber int   `json:"recalled_number"`
	RecallTimeMs   int64 `json:"recall_time_ms"`
}

type FinishSessionResponse struct {
	SessionId int64    `json:"session_id"`
	Status    string   `json:"status"`
	Trials    [2]Trial `json:"trials"`
}

type GetSessionsRequest struct {
	UserId int64 `json:"user_id"`
}

type GetSessionsResponse struct {
	Sessions []Session `json:"sessions"`
}

type GetSessionRequest struct {
	SessionId int64 `json:"session_id"`
}

type GetSessionResponse struct {
	Session Session `json:"session"`
}
