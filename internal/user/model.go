package user

import "time"

type User struct {
	Id           int64
	Username     string
	PasswordHash string
	TokenHash    string
	CreatedAt    time.Time
	Roles        []string
}
