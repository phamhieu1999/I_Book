package book

import (
	"context"

	"project1/internal/review"
)

type Service interface {
	List(ctx context.Context, opts ListOptions) ([]BookWithDetail, error)
	GetByID(ctx context.Context, id int64) (*BookWithDetail, error)
}

type service struct {
	coreRepo      CoreRepository
	detailRepo    DetailRepository
	cache         Cache
	reviewService review.Service
}

func NewService(core CoreRepository, detail DetailRepository, cache Cache, reviewSvc review.Service) Service {
	return &service{
		coreRepo:      core,
		detailRepo:    detail,
		cache:         cache,
		reviewService: reviewSvc,
	}
}

func (s *service) List(ctx context.Context, opts ListOptions) ([]BookWithDetail, error) {
	books, err := s.coreRepo.List(ctx, opts)
	if err != nil {
		return nil, err
	}
	// v1: chỉ trả core info, không load detail hàng loạt
	res := make([]BookWithDetail, 0, len(books))
	for _, b := range books {
		res = append(res, BookWithDetail{Book: b})
	}
	return res, nil
}

func (s *service) GetByID(ctx context.Context, id int64) (*BookWithDetail, error) {
	if s.cache != nil {
		if b, err := s.cache.GetByID(ctx, id); err == nil && b != nil {
			return b, nil
		}
	}

	core, err := s.coreRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	var detail *BookDetail
	if s.detailRepo != nil {
		detail, err = s.detailRepo.GetByBookID(ctx, id)
		if err != nil {
			return nil, err
		}
	}

	var summary *ReviewSummary
	if s.reviewService != nil {
		sr, err := s.reviewService.GetSummary(ctx, id)
		if err == nil && sr != nil {
			summary = &ReviewSummary{
				Average: sr.Average,
				Count:   sr.Count,
			}
		}
	}

	res := &BookWithDetail{
		Book:          *core,
		Detail:        detail,
		ReviewSummary: summary,
	}

	if s.cache != nil {
		_ = s.cache.SetByID(ctx, res)
	}

	return res, nil
}


