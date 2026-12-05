package application

import (
	"context"
	"go-docker-api/domain"

	"github.com/pkg/errors"
)

type UserUsecase interface {
	FindAll(ctx context.Context) ([]*domain.User, error)
}

type UserUsecaseImpl struct {
	userRepo domain.UserRepository
}

func NewUserUsecase(userRepo domain.UserRepository) UserUsecase {
	return &UserUsecaseImpl{
		userRepo: userRepo,
	}
}

func(uu *UserUsecaseImpl) FindAll(ctx context.Context) ([]*domain.User, error) {

	users, err := uu.userRepo.FindAll(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "UserUsecase.FindAll: failed to find all users")
	}

	return users, nil
}