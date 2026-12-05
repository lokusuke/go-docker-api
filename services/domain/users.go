package domain

import (
	"context"
	"time"
)

// Userエンティティ
type User struct {
	ID int
	Name  string
	Email string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Userエンティティに対して何ができるのかのルール
type UserRepository interface {
	FindAll(ctx context.Context) ([]*User, error)
}

