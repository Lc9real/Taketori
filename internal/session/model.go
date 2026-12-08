package session

import "time"

type Trial struct {
	Id              int64  `json:"id"`
	SessionId       int64  `json:"session_id"`
	TrialNumber     int    `json:"trial_number"`
	PresentedNumber int    `json:"presented_number"`
	LearningTimeMs  *int64 `json:"learning_time"`
	RecalledNumber  *int   `json:"recalled_number"`
	CorrectDigits   *int   `json:"correct_digits"`
	RecallTimeMs    *int64 `json:"recall_time"`
}

type Session struct {
	Id          int64      `json:"id"`
	UserId      int64      `json:"user_id"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	Trials      [2]Trial   `json:"trials"`
	Status      string     `json:"status"`
}

type SessionCreationResponse struct {
	SessionId    int64 `json:"session_id"`
	Number       int   `json:"number"`
	SecondNumber int   `json:"second_number"`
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
