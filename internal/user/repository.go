package user

import (
	"context"
	"database/sql"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) GetById(ctx context.Context, id int64) (*User, error) {
	user := &User{}

	err := r.DB.QueryRowContext(ctx, `SELECT id, username, password_hash, COALESCE(token_hash, ''), created_at
        FROM users
        WHERE id = ?`, id).Scan(
		&user.Id,
		&user.Username,
		&user.PasswordHash,
		&user.TokenHash,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *Repository) GetByUsername(ctx context.Context, username string) (*User, error) {
	user := &User{}

	err := r.DB.QueryRowContext(ctx, `
        SELECT id, username, password_hash, COALESCE(token_hash, ''), created_at
        FROM users
        WHERE username = ?
    `, username).Scan(
		&user.Id,
		&user.Username,
		&user.PasswordHash,
		&user.TokenHash,
		&user.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *Repository) Create(ctx context.Context, username string, passwordHash string) (int64, error) {
	result, err := r.DB.ExecContext(ctx, `
        INSERT INTO users (username, password_hash)
        VALUES (?, ?)
    `, username, passwordHash)

	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (r *Repository) GetByToken(ctx context.Context, tokenHash string) (*User, error) {
	rows, err := r.DB.QueryContext(
		ctx,
		`SELECT u.id, u.username, r.name
		 FROM users AS u
		 LEFT JOIN user_roles AS ur ON ur.user_id = u.id
		 LEFT JOIN roles AS r ON r.id = ur.role_id
		 WHERE u.token_hash = ?`,
		tokenHash,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var user User
	found := false

	for rows.Next() {
		var role sql.NullString

		if err := rows.Scan(
			&user.Id,
			&user.Username,
			&role,
		); err != nil {
			return nil, err
		}

		found = true

		if role.Valid {
			user.Roles = append(user.Roles, role.String)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if !found {
		return nil, sql.ErrNoRows
	}

	return &user, nil
}

// SetToken replaces the user's currently active token hash.
func (r *Repository) SetToken(ctx context.Context, userID int64, tokenHash string) error {
	_, err := r.DB.ExecContext(
		ctx,
		`UPDATE users
		 SET token_hash = ?
		 WHERE id = ?`,
		tokenHash,
		userID,
	)

	return err
}

// ClearToken invalidates the token only if it is still the
// token used by this request.
func (r *Repository) ClearToken(ctx context.Context, userID int64, tokenHash string) error {
	_, err := r.DB.ExecContext(
		ctx,
		`UPDATE users
		 SET token_hash = NULL
		 WHERE id = ? AND token_hash = ?`,
		userID,
		tokenHash,
	)

	return err
}
