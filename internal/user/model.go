package user

import "time"

type Role string

const (
	RoleClient Role = "client"
	RoleAdmin  Role = "admin"
)

type User struct {
	Id           int64
	Username     string
	PasswordHash string
	TokenHash    string
	CreatedAt    time.Time
	Roles        []Role
}
