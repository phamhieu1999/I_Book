package book

import (
	"context"

	"project1/internal/apperr"
)

type AdminService interface {
	Create(ctx context.Context, title, author string, price, stock int64) (*Book, error)
	Update(ctx context.Context, id int64, title, author string, price, stock int64) error
	Delete(ctx context.Context, id int64) error
}

type adminService struct {
	coreRepo CoreRepository
	cache    Cache
}

func NewAdminService(coreRepo CoreRepository, cache Cache) AdminService {
	return &adminService{
		coreRepo: coreRepo,
		cache:    cache,
	}
}

func (s *adminService) Create(ctx context.Context, title, author string, price, stock int64) (*Book, error) {
	if title == "" || author == "" {
		return nil, apperr.New(apperr.CodeInvalidInput, "title and author are required")
	}
	if price < 0 || stock < 0 {
		return nil, apperr.New(apperr.CodeInvalidInput, "price and stock must be non-negative")
	}
	b := &Book{
		Title: title,
		Author: author,
		Price: price,
		Stock: stock,
	}
	if err := s.coreRepo.Create(ctx, b); err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "create book failed", err)
	}
	return b, nil
}

func (s *adminService) Update(ctx context.Context, id int64, title, author string, price, stock int64) error {
	if title == "" || author == "" {
		return apperr.New(apperr.CodeInvalidInput, "title and author are required")
	}
	if price < 0 || stock < 0 {
		return apperr.New(apperr.CodeInvalidInput, "price and stock must be non-negative")
	}
	b := &Book{
		ID:     id,
		Title:  title,
		Author: author,
		Price:  price,
		Stock:  stock,
	}
	if err := s.coreRepo.Update(ctx, b); err != nil {
		return apperr.Wrap(apperr.CodeInternal, "update book failed", err)
	}
	// Invalidate cache
	if s.cache != nil {
		_ = s.cache.DeleteByID(ctx, id)
	}
	return nil
}

func (s *adminService) Delete(ctx context.Context, id int64) error {
	if err := s.coreRepo.Delete(ctx, id); err != nil {
		return apperr.Wrap(apperr.CodeInternal, "delete book failed", err)
	}
	// Invalidate cache
	if s.cache != nil {
		_ = s.cache.DeleteByID(ctx, id)
	}
	return nil
}

