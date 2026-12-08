package identity

import (
	"context"
)

type Role string

const (
	RoleClient Role = "client"
	RoleAdmin  Role = "admin"
)

type UserContext struct {
	Id        int64
	Roles     []Role
	TokenHash string
}

type contextKey struct{}

func WithUser(ctx context.Context, user UserContext) context.Context {
	return context.WithValue(ctx, contextKey{}, user)
}

func GetUser(ctx context.Context) (UserContext, bool) {
	user, ok := ctx.Value(contextKey{}).(UserContext)
	return user, ok
}

func (u UserContext) HasRole(role Role) bool {
	for _, userRole := range u.Roles {
		if userRole == role {
			return true
		}
	}

	return false
}

func (u UserContext) IsAdmin() bool {
	return u.HasRole(RoleAdmin)
}
