package user

import (
	"time"

	"github.com/Lc9real/Taketori/internal/identity"
)

type User struct {
	Id        int64
	Username  string
	Password  string
	TokenHash string
	CreatedAt time.Time
	Roles     []identity.Role
}

type UserResponse struct {
	Id        int64           `json:"id"`
	Username  string          `json:"username"`
	CreatedAt time.Time       `json:"created_at"`
	Roles     []identity.Role `json:"roles"`
}

type UserCreationRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserCreationResponse struct {
	Id int64 `json:"id"`
}

type RoleAssignRequest struct {
	Id   int64         `json:"id"`
	Role identity.Role `json:"role"`
}

type RoleRemovalRequest struct {
	Id   int64         `json:"id"`
	Role identity.Role `json:"role"`
}

type UsersResponse struct {
	Users []UserResponse `json:"users"`
}

type PasswordCangeRequest struct {
	UserId      int64  `json:"user_id"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	OldPassword string `json:"old_password"`
}
