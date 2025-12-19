package coupon

import "time"

type Coupon struct {
	ID             int64     `json:"id"`
	Code           string    `json:"code"`
	DiscountType   string    `json:"discount_type"`   // "percent" or "fixed"
	DiscountValue  int64     `json:"discount_value"`  // nếu percent: 10 = 10%, nếu fixed: 10000 = 10000 VND
	MinOrderValue  int64     `json:"min_order_value"`
	MaxUsage       *int64    `json:"max_usage"`       // NULL = unlimited
	UsedCount      int64     `json:"used_count"`
	ExpiresAt      *time.Time `json:"expires_at"`
	CreatedAt      time.Time `json:"created_at"`
}

type ListOptions struct {
	Limit  int
	Offset int
	Search string // search by code
}

type ListResponse struct {
	Coupons []*Coupon `json:"coupons"`
	Total   int       `json:"total"`
	Limit   int       `json:"limit"`
	Offset  int       `json:"offset"`
}

type Stats struct {
	TotalCoupons    int64 `json:"total_coupons"`
	ActiveCoupons   int64 `json:"active_coupons"`   // chưa hết hạn và chưa đạt max usage
	ExpiredCoupons  int64 `json:"expired_coupons"`
	TotalUsage      int64 `json:"total_usage"`       // tổng số lần sử dụng
}

