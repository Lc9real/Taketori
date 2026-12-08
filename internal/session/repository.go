package session

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
)

var ErrSessionNotFound = errors.New("session not found")
var ErrAlreadyProcessed = errors.New("trial or session has already been processed")

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) GetTrialsBySession(ctx context.Context, sessionId int64) ([2]Trial, error) {
	trials := [2]Trial{}

	rs, err := r.DB.QueryContext(ctx, `SELECT id, session_id, trial_number, presented_number, learning_time_ms, recalled_number, correct_digits, recall_time_ms
        FROM trials
        WHERE session_id = ?`,
		sessionId)
	if err != nil {
		return [2]Trial{}, err
	}
	defer rs.Close()

	for rs.Next() {
		trial := &Trial{}
		if err := rs.Scan(
			&trial.Id,
			&trial.SessionId,
			&trial.TrialNumber,
			&trial.PresentedNumber,
			&trial.LearningTimeMs,
			&trial.RecalledNumber,
			&trial.CorrectDigits,
			&trial.RecallTimeMs,
		); err != nil {
			return [2]Trial{}, err
		}

		if trial.TrialNumber != 0 && trial.TrialNumber != 1 {
			slog.Error(
				"Ignoring trial with invalid trial number",
				"session_id", sessionId,
				"trial_number", trial.TrialNumber,
				"trial_id", trial.Id,
			)
			continue
		}
		trials[trial.TrialNumber] = *trial
	}
	if err := rs.Err(); err != nil {
		return [2]Trial{}, err
	}
	return trials, nil
}

func (r *Repository) GetTrialsById(ctx context.Context, id int64) (*Trial, error) {
	trial := &Trial{}

	err := r.DB.QueryRowContext(ctx, `SELECT id, session_id, trial_number, presented_number, learning_time_ms, recalled_number, correct_digits, recall_time_ms
        FROM trials
        WHERE id = ?`, id).Scan(
		&trial.Id,
		&trial.SessionId,
		&trial.TrialNumber,
		&trial.PresentedNumber,
		&trial.LearningTimeMs,
		&trial.RecalledNumber,
		&trial.CorrectDigits,
		&trial.RecallTimeMs,
	)

	if err != nil {
		return nil, err
	}

	return trial, nil
}

func (r *Repository) GetSessionById(ctx context.Context, id int64) (*Session, error) {
	session := &Session{}

	err := r.DB.QueryRowContext(ctx, `SELECT id, user_id, started_at, completed_at, status
        FROM sessions
        WHERE id = ?`, id).Scan(
		&session.Id,
		&session.UserId,
		&session.StartedAt,
		&session.CompletedAt,
		&session.Status,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}

	trials, err := r.GetTrialsBySession(ctx, id)
	if err != nil {
		return nil, err
	}
	session.Trials = trials

	return session, nil
}

func (r *Repository) GetSessionsByUser(ctx context.Context, userId int64) ([]Session, error) {
	sessions := []Session{}

	rs, err := r.DB.QueryContext(ctx, `SELECT id, user_id, started_at, completed_at, status
        FROM sessions
        WHERE user_id = ?`, userId)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	for rs.Next() {
		session := &Session{}
		if err := rs.Scan(
			&session.Id,
			&session.UserId,
			&session.StartedAt,
			&session.CompletedAt,
			&session.Status,
		); err != nil {
			return nil, err
		}

		sessions = append(sessions, *session)
	}
	if err := rs.Err(); err != nil {
		rs.Close()
		return nil, err
	}

	if err := rs.Close(); err != nil {
		return nil, err
	}

	for i, session := range sessions {
		trials, err := (r.GetTrialsBySession(ctx, session.Id))
		if err != nil {
			return nil, err
		}

		sessions[i].Trials = trials
	}

	return sessions, nil
}

// Todo: Figure out trial and experiment if send both when oden if both nums are generated if both trials are generated
func (r *Repository) CreateSession(ctx context.Context, userId int64) (int64, error) {
	result, err := r.DB.ExecContext(ctx, `
        INSERT INTO sessions (user_id)
        VALUES (?)
    `, userId)

	if err != nil {
		return 0, err
	}

	sessionId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return sessionId, nil
}

func (r *Repository) CreateTrial(ctx context.Context, sessionId int64, trialNumber int, presentedNumber int) (int64, error) {
	if trialNumber != 0 && trialNumber != 1 {
		return 0, fmt.Errorf("Trial number can only be 0 or 1")
	}

	result, err := r.DB.ExecContext(ctx, `
        INSERT INTO trials (session_id, trial_number, presented_number)
        VALUES (?, ?, ?)
    `, sessionId, trialNumber, presentedNumber)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (r *Repository) FinishTrial(ctx context.Context, id int64, learningTimeMs int64, recalledNumber int, correctDigits int, recallTimeMs int64) error {
	_, err := r.DB.ExecContext(ctx, `
        UPDATE Trials
		SET learning_time_ms = ?, recalled_number = ?, correct_digits = ?, recall_time_ms = ?
		WHERE id = ?
    `, learningTimeMs, recalledNumber, correctDigits, recallTimeMs, id)

	return err
}

func (r *Repository) FinalizeSession(ctx context.Context, id int64, finished bool) error {
	var status string
	if finished {
		status = "completed"
	} else {
		status = "abandoned"
	}

	_, err := r.DB.ExecContext(ctx, `
        UPDATE sessions
		SET status = ?, completed_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status = 'in_progress'
    `, status, id)

	return err
}

func (r *Repository) CreateSessionWithFirstTrial(ctx context.Context, userId int64, presentedNumber int, secondNumber int) (int64, error) {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		UPDATE sessions
		SET status = 'abandoned', completed_at = CURRENT_TIMESTAMP
		WHERE user_id = ? AND status = 'in_progress'
	`, userId)

	if err != nil {
		return 0, err
	}

	result, err := tx.ExecContext(ctx, `
        INSERT INTO sessions (user_id)
        VALUES (?)
    `, userId)
	if err != nil {
		return 0, err
	}

	sessionId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO trials (session_id, trial_number, presented_number)
        VALUES (?, 0, ?), (?, 1, ?)
    `, sessionId, presentedNumber, sessionId, secondNumber)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return sessionId, nil
}

func (r *Repository) FinishTrialAndCreateNext(
	ctx context.Context,
	trialId int64,
	sessionId int64,
	learningTimeMs int64,
	recalledNumber int,
	correctDigits int,
	recallTimeMs int64,
	_ int,
) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
        UPDATE trials
        SET learning_time_ms = ?,
            recalled_number = ?,
            correct_digits = ?,
            recall_time_ms = ?
        WHERE id = ?
			AND session_id = ?
			AND learning_time_ms IS NULL
			AND EXISTS (
				SELECT 1
				FROM sessions
				WHERE id = trials.session_id
					AND status = 'in_progress'
  )
    `,
		learningTimeMs,
		recalledNumber,
		correctDigits,
		recallTimeMs,
		trialId,
		sessionId,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrAlreadyProcessed
	}

	return tx.Commit()
}

func (r *Repository) FinishTrialAndFinalizeSession(
	ctx context.Context,
	trialId int64,
	sessionId int64,
	learningTimeMs int64,
	recalledNumber int,
	correctDigits int,
	recallTimeMs int64,
) error {
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `
        UPDATE trials
        SET learning_time_ms = ?,
            recalled_number = ?,
            correct_digits = ?,
            recall_time_ms = ?
        WHERE id = ?
          AND session_id = ?
          AND learning_time_ms IS NULL
          AND EXISTS (SELECT 1 FROM trials AS first WHERE first.session_id = trials.session_id AND first.trial_number = 0 AND first.recalled_number IS NOT NULL)
    `,
		learningTimeMs,
		recalledNumber,
		correctDigits,
		recallTimeMs,
		trialId,
		sessionId,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrAlreadyProcessed
	}

	result, err = tx.ExecContext(ctx, `
        UPDATE sessions
        SET status = 'completed',
            completed_at = CURRENT_TIMESTAMP
        WHERE id = ?
          AND status = 'in_progress'
    `, sessionId)
	if err != nil {
		return err
	}

	affected, err = result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrAlreadyProcessed
	}

	return tx.Commit()
}
