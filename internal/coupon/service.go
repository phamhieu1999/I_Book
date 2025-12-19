package coupon

import (
	"context"
	"time"

	"project1/internal/apperr"
)

type Service interface {
	ValidateAndApply(ctx context.Context, code string, orderTotal int64) (discountAmount int64, coupon *Coupon, err error)
	IncrementUsage(ctx context.Context, code string) error
	Create(ctx context.Context, code string, discountType string, discountValue, minOrderValue int64, maxUsage *int64, expiresAt *time.Time) (*Coupon, error)
	List(ctx context.Context, opts ListOptions) (*ListResponse, error)
	GetByID(ctx context.Context, id int64) (*Coupon, error)
	Update(ctx context.Context, id int64, code string, discountType string, discountValue, minOrderValue int64, maxUsage *int64, expiresAt *time.Time) (*Coupon, error)
	Delete(ctx context.Context, id int64) error
	GetStats(ctx context.Context) (*Stats, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) ValidateAndApply(ctx context.Context, code string, orderTotal int64) (int64, *Coupon, error) {
	if code == "" {
		return 0, nil, nil // không có coupon
	}

	c, err := s.repo.GetByCode(ctx, code)
	if err != nil {
		return 0, nil, apperr.New(apperr.CodeInvalidInput, "invalid coupon code")
	}

	// Check expires
	if c.ExpiresAt != nil && c.ExpiresAt.Before(time.Now()) {
		return 0, nil, apperr.New(apperr.CodeInvalidInput, "coupon expired")
	}

	// Check usage limit
	if c.MaxUsage != nil && c.UsedCount >= *c.MaxUsage {
		return 0, nil, apperr.New(apperr.CodeInvalidInput, "coupon usage limit reached")
	}

	// Check min order value
	if orderTotal < c.MinOrderValue {
		return 0, nil, apperr.New(apperr.CodeInvalidInput, "order total below minimum required")
	}

	// Calculate discount
	var discount int64
	if c.DiscountType == "percent" {
		discount = (orderTotal * c.DiscountValue) / 100
	} else if c.DiscountType == "fixed" {
		discount = c.DiscountValue
		if discount > orderTotal {
			discount = orderTotal // không giảm quá tổng tiền
		}
	} else {
		return 0, nil, apperr.New(apperr.CodeInternal, "invalid discount type")
	}

	return discount, c, nil
}

func (s *service) IncrementUsage(ctx context.Context, code string) error {
	return s.repo.IncrementUsage(ctx, code)
}

func (s *service) Create(ctx context.Context, code string, discountType string, discountValue, minOrderValue int64, maxUsage *int64, expiresAt *time.Time) (*Coupon, error) {
	if code == "" {
		return nil, apperr.New(apperr.CodeInvalidInput, "code is required")
	}
	if discountType != "percent" && discountType != "fixed" {
		return nil, apperr.New(apperr.CodeInvalidInput, "discount_type must be 'percent' or 'fixed'")
	}
	if discountValue <= 0 {
		return nil, apperr.New(apperr.CodeInvalidInput, "discount_value must be positive")
	}
	if minOrderValue < 0 {
		return nil, apperr.New(apperr.CodeInvalidInput, "min_order_value must be non-negative")
	}
	if expiresAt != nil && expiresAt.Before(time.Now()) {
		return nil, apperr.New(apperr.CodeInvalidInput, "expires_at must be in the future")
	}

	c := &Coupon{
		Code:          code,
		DiscountType:  discountType,
		DiscountValue: discountValue,
		MinOrderValue: minOrderValue,
		MaxUsage:      maxUsage,
		ExpiresAt:     expiresAt,
		UsedCount:     0,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "create coupon failed", err)
	}
	return c, nil
}

func (s *service) List(ctx context.Context, opts ListOptions) (*ListResponse, error) {
	if opts.Limit <= 0 {
		opts.Limit = 20
	}
	if opts.Limit > 100 {
		opts.Limit = 100
	}

	coupons, total, err := s.repo.List(ctx, opts.Limit, opts.Offset, opts.Search)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "list coupons failed", err)
	}

	return &ListResponse{
		Coupons: coupons,
		Total:   total,
		Limit:   opts.Limit,
		Offset:  opts.Offset,
	}, nil
}

func (s *service) GetByID(ctx context.Context, id int64) (*Coupon, error) {
	c, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeNotFound, "coupon not found", err)
	}
	return c, nil
}

func (s *service) Update(ctx context.Context, id int64, code string, discountType string, discountValue, minOrderValue int64, maxUsage *int64, expiresAt *time.Time) (*Coupon, error) {
	// Validate
	if code == "" {
		return nil, apperr.New(apperr.CodeInvalidInput, "code is required")
	}
	if discountType != "percent" && discountType != "fixed" {
		return nil, apperr.New(apperr.CodeInvalidInput, "discount_type must be 'percent' or 'fixed'")
	}
	if discountValue <= 0 {
		return nil, apperr.New(apperr.CodeInvalidInput, "discount_value must be positive")
	}
	if minOrderValue < 0 {
		return nil, apperr.New(apperr.CodeInvalidInput, "min_order_value must be non-negative")
	}
	if expiresAt != nil && expiresAt.Before(time.Now()) {
		return nil, apperr.New(apperr.CodeInvalidInput, "expires_at must be in the future")
	}

	// Get existing coupon to preserve used_count
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeNotFound, "coupon not found", err)
	}

	c := &Coupon{
		ID:            id,
		Code:          code,
		DiscountType:  discountType,
		DiscountValue: discountValue,
		MinOrderValue: minOrderValue,
		MaxUsage:      maxUsage,
		ExpiresAt:     expiresAt,
		UsedCount:     existing.UsedCount, // preserve
		CreatedAt:     existing.CreatedAt, // preserve
	}

	if err := s.repo.Update(ctx, id, c); err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "update coupon failed", err)
	}

	return c, nil
}

func (s *service) Delete(ctx context.Context, id int64) error {
	// Check if exists
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return apperr.Wrap(apperr.CodeNotFound, "coupon not found", err)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return apperr.Wrap(apperr.CodeInternal, "delete coupon failed", err)
	}
	return nil
}

func (s *service) GetStats(ctx context.Context) (*Stats, error) {
	stats, err := s.repo.GetStats(ctx)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "get coupon stats failed", err)
	}
	return stats, nil
}

