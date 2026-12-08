package user

import (
	"context"
	"errors"

	"github.com/Lc9real/Taketori/internal/identity"
)

var (
	ErrNoAccess        = errors.New("access denied")
	ErrSessionInactive = errors.New("session is not in progress")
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

func (s *Service) GetUsers(ctx context.Context, user identity.UserContext) (UsersResponse, error) {
	if !user.HasRole(identity.RoleAdmin) {
		return UsersResponse{}, ErrNoAccess
	}
	users, err := s.Repo.GetUsers(ctx)
	if err != nil {
		return UsersResponse{}, err
	}
	return UsersResponse{Users: users}, nil

}

func (s *Service) CreateUser(ctx context.Context, req UserCreationRequest, admin identity.UserContext) (UserCreationResponse, error) {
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
	if !user.HasRole(identity.RoleAdmin) {
		if req.UserId != 0 && req.UserId != user.Id {
			return ErrNoAccess
		}
		userPass, err := s.Repo.GetById(ctx, user.Id)
		if err != nil {
			return err
		}
		// TODO: user not found
		req.UserId = user.Id
		if userPass.Password != req.OldPassword {
			return ErrNoAccess
		}
	}

	err := s.Repo.ChangePassword(ctx, req.UserId, req.Password)
	return err

}
