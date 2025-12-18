package wishlist

import (
	"context"

	"project1/internal/apperr"
)

type Service interface {
	Add(ctx context.Context, userID, bookID int64) error
	Remove(ctx context.Context, userID, bookID int64) error
	List(ctx context.Context, userID int64) ([]ItemWithBook, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Add(ctx context.Context, userID, bookID int64) error {
	if bookID <= 0 {
		return apperr.New(apperr.CodeInvalidInput, "invalid book id")
	}
	return s.repo.Add(ctx, userID, bookID)
}

func (s *service) Remove(ctx context.Context, userID, bookID int64) error {
	if bookID <= 0 {
		return apperr.New(apperr.CodeInvalidInput, "invalid book id")
	}
	return s.repo.Remove(ctx, userID, bookID)
}

func (s *service) List(ctx context.Context, userID int64) ([]ItemWithBook, error) {
	return s.repo.ListByUser(ctx, userID)
}


