package review

import (
	"context"
	"time"

	"project1/internal/apperr"
)

type Service interface {
	Create(ctx context.Context, userID, bookID int64, rating int, content string) error
	ListByBook(ctx context.Context, bookID int64, limit, offset int64) ([]Review, error)
	GetSummary(ctx context.Context, bookID int64) (*Summary, error)
}

type service struct {
	repo Repository
}

func NewService(r Repository) Service {
	return &service{repo: r}
}

func (s *service) Create(ctx context.Context, userID, bookID int64, rating int, content string) error {
	if rating < 1 || rating > 5 {
		return apperr.New(apperr.CodeInvalidInput, "rating must be between 1 and 5")
	}
	r := &Review{
		BookID:    bookID,
		UserID:    userID,
		Rating:    rating,
		Content:   content,
		CreatedAt: time.Now(),
	}
	return s.repo.Create(ctx, r)
}

func (s *service) ListByBook(ctx context.Context, bookID int64, limit, offset int64) ([]Review, error) {
	return s.repo.ListByBook(ctx, bookID, limit, offset)
}

func (s *service) GetSummary(ctx context.Context, bookID int64) (*Summary, error) {
	return s.repo.GetSummary(ctx, bookID)
}


