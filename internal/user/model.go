package user

import (
	"time"

	"github.com/Lc9real/Taketori/internal/identity"
)

type User struct {
	Id           int64
	Username     string
	PasswordHash string
	TokenHash    string
	CreatedAt    time.Time
	Roles        []identity.Role
}

type UserCreationRequest struct {
	username     string
	passwordHash string
}

type UserCreationResponse struct {
	Id int64
}

type RoleAssignRequest struct {
	Id   int64
	Role identity.Role
}
