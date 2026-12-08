package user

import (
	"context"
	"errors"

	"github.com/Lc9real/Taketori/internal/identity"
)

var (
	ErrNoAccess        = errors.New("access denied")
	ErrSessionInactive = errors.New("session is not in progress")
	ErrEmptyValues     = errors.New("empty values")
)

type Service struct {
	Repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{Repo: repo}
}

func (s *Service) GetUser(ctx context.Context, id int64) (*User, error) {
	return s.Repo.GetById(ctx, id)
}

func (s *Service) GetCurrentUser(ctx context.Context, user identity.UserContext) (UserResponse, error) {
	userFull, err := s.Repo.GetById(ctx, user.Id)
	if err != nil {
		return UserResponse{}, err
	}
	return UserResponse{Id: userFull.Id, Username: userFull.Username, CreatedAt: userFull.CreatedAt, Roles: user.Roles}, nil
}

func (s *Service) GetUsers(ctx context.Context, user identity.UserContext) (UsersResponse, error) {
	if !user.HasRole(identity.RoleAdmin) {
		return UsersResponse{}, ErrNoAccess
	}
	usersFull, err := s.Repo.GetUsers(ctx)
	if err != nil {
		return UsersResponse{}, err
	}
	users := []UserResponse{}
	for _, user := range usersFull {
		users = append(users, UserResponse{
			Id:        user.Id,
			Username:  user.Username,
			CreatedAt: user.CreatedAt,
			Roles:     user.Roles,
		})
	}
	return UsersResponse{Users: users}, nil

}

func (s *Service) CreateUser(ctx context.Context, req UserCreationRequest, admin identity.UserContext) (UserCreationResponse, error) {
	if req.Password == "" || req.Username == "" {
		return UserCreationResponse{}, ErrEmptyValues
	}

	if !admin.HasRole(identity.RoleAdmin) {
		return UserCreationResponse{}, ErrNoAccess
	}
	userId, err := s.Repo.CreateUser(ctx, req.Username, req.Password)
	if err != nil {
		return UserCreationResponse{}, err
	}
	err = s.Repo.AddRole(ctx, userId, identity.RoleClient)
	if err != nil {
		return UserCreationResponse{}, err
	}
	return UserCreationResponse{Id: userId}, nil
}

func (s *Service) AssignRoleToUser(ctx context.Context, req RoleAssignRequest, admin identity.UserContext) error {
	if !admin.HasRole(identity.RoleAdmin) {
		return ErrNoAccess
	}
	err := s.Repo.AddRole(ctx, req.Id, req.Role)
	if err != nil {
		return err
	}
	return nil
}

func (s *Service) ChangePassword(ctx context.Context, req PasswordCangeRequest, user identity.UserContext) error {
	if req.Password == "" {
		return ErrEmptyValues
	}
	if req.UserId == 0 {
		req.UserId = user.Id
	}
	if !user.HasRole(identity.RoleAdmin) {
		if req.UserId != 0 && req.UserId != user.Id {
			return ErrNoAccess
		}
		userPass, err := s.Repo.GetById(ctx, user.Id)
		if err != nil {
			return err
		}
		// TODO: user not found
		if userPass.Password != req.OldPassword {
			return ErrNoAccess
		}
	}

	err := s.Repo.ChangePassword(ctx, req.UserId, req.Password)
	return err

}

func (s *Service) RemoveRoleFromUser(ctx context.Context, req RoleRemovalRequest, admin identity.UserContext) error {
	if !admin.HasRole(identity.RoleAdmin) {
		return ErrNoAccess
	}
	err := s.Repo.RemoveRole(ctx, req.Id, req.Role)
	if err != nil {
		return err
	}
	return nil
}
