package cart

import (
	"context"

	"project1/internal/apperr"
	"project1/internal/book"
)

type Service interface {
	GetCart(ctx context.Context, userID int64) (*Cart, error)
	AddItem(ctx context.Context, userID, bookID, qty int64) error
	Clear(ctx context.Context, userID int64) error
}

type service struct {
	repo     Repository
	bookRepo book.CoreRepository
}

func NewService(r Repository, bookRepo book.CoreRepository) Service {
	return &service{
		repo:     r,
		bookRepo: bookRepo,
	}
}

func (s *service) GetCart(ctx context.Context, userID int64) (*Cart, error) {
	return s.repo.GetCart(ctx, userID)
}

func (s *service) AddItem(ctx context.Context, userID, bookID, qty int64) error {
	if qty <= 0 {
		return apperr.New(apperr.CodeInvalidInput, "quantity must be positive")
	}
	b, err := s.bookRepo.GetByID(ctx, bookID)
	if err != nil {
		return apperr.Wrap(apperr.CodeInternal, "get book failed", err)
	}
	if b.Stock < qty {
		return apperr.New(apperr.CodeInvalidInput, "not enough stock")
	}
	return s.repo.AddOrUpdateItem(ctx, userID, bookID, b.Price, qty)
}

func (s *service) Clear(ctx context.Context, userID int64) error {
	return s.repo.Clear(ctx, userID)
}


