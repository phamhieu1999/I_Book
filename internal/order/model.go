package order

import "time"

type Order struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	TotalAmount  int64     `json:"total_amount"`
	Status       string    `json:"status"`
	CouponCode   *string   `json:"coupon_code,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Item struct {
	BookID   int64 `json:"book_id"`
	Quantity int64 `json:"quantity"`
	Price    int64 `json:"price"`
}

type OrderWithItems struct {
	Order
	Items []Item `json:"items"`
}

type OrderListResponse struct {
	Orders []Order `json:"orders"`
	NextCursor *string `json:"next_cursor,omitempty"` // ISO8601 timestamp của order cuối cùng
	HasMore bool `json:"has_more"`
}

type AdminListOptions struct {
	Limit   int
	Offset  int
	Status  string // filter by status
	UserID  *int64 // filter by user_id
	StartDate *time.Time // filter by created_at >= start_date
	EndDate   *time.Time // filter by created_at <= end_date
}

type AdminListResponse struct {
	Orders []OrderWithItems `json:"orders"`
	Total  int              `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}


