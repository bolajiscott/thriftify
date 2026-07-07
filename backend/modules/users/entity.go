package users

import (
	"context"
	"time"
)

type Users struct {
	ID           string
	CreatedAt    time.Time
	Firstname    string
	Lastname     string
	Email        string
	PasswordHash string
}

type UserRepository interface {
	Save(ctx context.Context, user *Users) (string, error)
	GetUserByEmail(ctx context.Context, email string) (*Users, error)
	GetUserByID(ctx context.Context, userId string) (*Users, error)
}
