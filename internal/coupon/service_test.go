package coupon

import (
	"context"
	"testing"
	"time"

	"project1/internal/apperr"
)

type fakeCouponRepo struct {
	coupons map[string]*Coupon
	couponsByID map[int64]*Coupon
	nextID  int64
	createErr error
	getErr   error
	updateErr error
	deleteErr error
}

func (f *fakeCouponRepo) GetByCode(ctx context.Context, code string) (*Coupon, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.coupons == nil {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	c, ok := f.coupons[code]
	if !ok {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	return c, nil
}

func (f *fakeCouponRepo) GetByID(ctx context.Context, id int64) (*Coupon, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.couponsByID == nil {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	c, ok := f.couponsByID[id]
	if !ok {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	return c, nil
}

func (f *fakeCouponRepo) IncrementUsage(ctx context.Context, code string) error {
	if f.coupons == nil {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	c, ok := f.coupons[code]
	if !ok {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	c.UsedCount++
	return nil
}

func (f *fakeCouponRepo) Create(ctx context.Context, c *Coupon) error {
	if f.createErr != nil {
		return f.createErr
	}
	if f.coupons == nil {
		f.coupons = make(map[string]*Coupon)
		f.couponsByID = make(map[int64]*Coupon)
	}
	f.nextID++
	c.ID = f.nextID
	c.CreatedAt = time.Now()
	f.coupons[c.Code] = c
	f.couponsByID[c.ID] = c
	return nil
}

func (f *fakeCouponRepo) List(ctx context.Context, limit, offset int, search string) ([]*Coupon, int, error) {
	var result []*Coupon
	for _, c := range f.coupons {
		if search == "" || contains(c.Code, search) {
			result = append(result, c)
		}
	}
	return result, len(result), nil
}

func (f *fakeCouponRepo) Update(ctx context.Context, id int64, c *Coupon) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	if f.couponsByID == nil {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	existing, ok := f.couponsByID[id]
	if !ok {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	existing.Code = c.Code
	existing.DiscountType = c.DiscountType
	existing.DiscountValue = c.DiscountValue
	existing.MinOrderValue = c.MinOrderValue
	existing.MaxUsage = c.MaxUsage
	existing.ExpiresAt = c.ExpiresAt
	return nil
}

func (f *fakeCouponRepo) Delete(ctx context.Context, id int64) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if f.couponsByID == nil {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	c, ok := f.couponsByID[id]
	if !ok {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	delete(f.coupons, c.Code)
	delete(f.couponsByID, id)
	return nil
}

func (f *fakeCouponRepo) GetStats(ctx context.Context) (*Stats, error) {
	stats := &Stats{
		TotalCoupons: int64(len(f.coupons)),
	}
	now := time.Now()
	for _, c := range f.coupons {
		if c.ExpiresAt != nil && c.ExpiresAt.After(now) {
			if c.MaxUsage == nil || c.UsedCount < *c.MaxUsage {
				stats.ActiveCoupons++
			}
		}
		if c.ExpiresAt != nil && c.ExpiresAt.Before(now) {
			stats.ExpiredCoupons++
		}
		stats.TotalUsage += c.UsedCount
	}
	return stats, nil
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0)
}

func TestCreateCoupon_Success(t *testing.T) {
	repo := &fakeCouponRepo{}
	svc := NewService(repo)

	expiresAt := time.Now().Add(24 * time.Hour)
	maxUsage := int64(100)
	c, err := svc.Create(context.Background(), "TEST2024", "percent", 20, 100000, &maxUsage, &expiresAt)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.ID == 0 {
		t.Fatal("expected coupon ID to be set")
	}
	if c.Code != "TEST2024" {
		t.Fatalf("expected code TEST2024, got %s", c.Code)
	}
}

func TestCreateCoupon_InvalidInput(t *testing.T) {
	repo := &fakeCouponRepo{}
	svc := NewService(repo)

	// Empty code
	_, err := svc.Create(context.Background(), "", "percent", 20, 0, nil, nil)
	if err == nil {
		t.Fatal("expected error for empty code")
	}

	// Invalid discount type
	_, err = svc.Create(context.Background(), "TEST", "invalid", 20, 0, nil, nil)
	if err == nil {
		t.Fatal("expected error for invalid discount type")
	}

	// Negative discount value
	_, err = svc.Create(context.Background(), "TEST", "percent", -10, 0, nil, nil)
	if err == nil {
		t.Fatal("expected error for negative discount value")
	}
}

func TestValidateAndApply_ExpiredCoupon(t *testing.T) {
	repo := &fakeCouponRepo{
		coupons: map[string]*Coupon{
			"EXPIRED": {
				ID:            1,
				Code:          "EXPIRED",
				DiscountType:  "percent",
				DiscountValue: 20,
				MinOrderValue: 0,
				ExpiresAt:     timePtr(time.Now().Add(-24 * time.Hour)),
			},
		},
	}
	svc := NewService(repo)

	_, _, err := svc.ValidateAndApply(context.Background(), "EXPIRED", 100000)
	if err == nil {
		t.Fatal("expected error for expired coupon")
	}
}

func TestListCoupons(t *testing.T) {
	repo := &fakeCouponRepo{
		coupons: map[string]*Coupon{
			"TEST1": {ID: 1, Code: "TEST1"},
			"TEST2": {ID: 2, Code: "TEST2"},
		},
		couponsByID: map[int64]*Coupon{
			1: {ID: 1, Code: "TEST1"},
			2: {ID: 2, Code: "TEST2"},
		},
	}
	svc := NewService(repo)

	resp, err := svc.List(context.Background(), ListOptions{
		Limit:  10,
		Offset: 0,
		Search: "",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Total != 2 {
		t.Fatalf("expected 2 coupons, got %d", resp.Total)
	}
}

func timePtr(t time.Time) *time.Time {
	return &t
}

