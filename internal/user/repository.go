package user

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Lc9real/Taketori/internal/identity"
)

var (
	ErrRoleNotFound      = errors.New("role not found")
	ErrRoleAlreadyExists = errors.New("user already has this role")
	ErrRoleNotAssigned   = errors.New("role is not assigned to user")
	ErrUserNotFound      = errors.New("user not found")
)

const (
	roleClientId int64 = 1
	roleAdminId  int64 = 2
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
		&user.Password,
		&user.TokenHash,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	user.Roles, err = r.getRoles(ctx, user.Id)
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
		&user.Password,
		&user.TokenHash,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	user.Roles, err = r.getRoles(ctx, user.Id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *Repository) CreateUser(ctx context.Context, username string, passwordHash string) (int64, error) {
	result, err := r.DB.ExecContext(ctx, `
		INSERT INTO users (username, password_hash)
		VALUES (?, ?)
	`, username, passwordHash)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func (r *Repository) GetUsers(ctx context.Context) ([]User, error) {
	users := []User{}

	rs, err := r.DB.QueryContext(ctx, `SELECT id, username, created_at FROM users`)
	if err != nil {
		return nil, err
	}
	defer rs.Close()

	for rs.Next() {
		user := User{}

		if err := rs.Scan(
			&user.Id,
			&user.Username,
			&user.CreatedAt,
		); err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rs.Err(); err != nil {
		return nil, err
	}

	if err := rs.Close(); err != nil {
		return nil, err
	}

	for i := range users {
		users[i].Roles, err = r.getRoles(ctx, users[i].Id)
		if err != nil {
			return nil, err
		}
	}

	return users, nil
}

func (r *Repository) AddRole(ctx context.Context, userId int64, role identity.Role) error {
	roleId, err := roleToId(role)
	if err != nil {
		return err
	}

	result, err := r.DB.ExecContext(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		VALUES (?, ?)
		ON CONFLICT(user_id, role_id) DO NOTHING`,
		userId, roleId)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	}
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrRoleAlreadyExists
	}

	return nil
}

func (r *Repository) RemoveRole(ctx context.Context, userId int64, role identity.Role) error {
	roleId, err := roleToId(role)
	if err != nil {
		return err
	}

	result, err := r.DB.ExecContext(ctx, `
		DELETE FROM user_roles
		WHERE user_id = ?
		AND role_id = ?
		AND (
			role_id != ?
			OR EXISTS (
				SELECT 1
				FROM user_roles AS other
				WHERE other.role_id = ?
					AND other.user_id != ?
			)
		)
	`,
		userId,
		roleId,
		roleAdminId,
		roleAdminId,
		userId,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrRoleNotAssigned
	}

	return nil
}

func (r *Repository) GetByToken(ctx context.Context, tokenHash string) (*User, error) {
	user := &User{}

	err := r.DB.QueryRowContext(ctx, `
		SELECT id, username, password_hash,
		       COALESCE(token_hash, ''), created_at
		FROM users
		WHERE token_hash = ?
	`, tokenHash).Scan(
		&user.Id,
		&user.Username,
		&user.Password,
		&user.TokenHash,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	user.Roles, err = r.getRoles(ctx, user.Id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *Repository) getRoles(ctx context.Context, userId int64) ([]identity.Role, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT role_id
		FROM user_roles
		WHERE user_id = ?
		ORDER BY role_id
	`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := []identity.Role{}

	for rows.Next() {
		var roleId int64

		if err := rows.Scan(&roleId); err != nil {
			return nil, err
		}

		role, err := idToRole(roleId)
		if err != nil {
			return nil, err
		}

		roles = append(roles, role)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return roles, nil
}

func roleToId(role identity.Role) (int64, error) {
	switch role {
	case identity.RoleClient:
		return roleClientId, nil
	case identity.RoleAdmin:
		return roleAdminId, nil
	default:
		return 0, ErrRoleNotFound
	}
}

func idToRole(id int64) (identity.Role, error) {
	switch id {
	case roleClientId:
		return identity.RoleClient, nil
	case roleAdminId:
		return identity.RoleAdmin, nil
	default:
		return "", ErrRoleNotFound
	}
}

// SetToken replaces the user's currently active token hash.
func (r *Repository) SetToken(ctx context.Context, userId int64, tokenHash string) error {
	result, err := r.DB.ExecContext(
		ctx,
		`UPDATE users
		SET token_hash = ?
		WHERE id = ?`,
		tokenHash,
		userId,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// ClearToken invalidates the token only if it is still the
// token used by this request.
func (r *Repository) ClearToken(ctx context.Context, userId int64, tokenHash string) error {
	_, err := r.DB.ExecContext(ctx,
		`UPDATE users
		SET token_hash = NULL
		WHERE id = ? AND token_hash = ?`,
		userId,
		tokenHash,
	)

	return err
}

func (r *Repository) ChangePassword(ctx context.Context, userId int64, passwordHash string) error {
	result, err := r.DB.ExecContext(
		ctx,
		`UPDATE users
		SET password_hash = ?
		WHERE id = ?`,
		passwordHash,
		userId,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
