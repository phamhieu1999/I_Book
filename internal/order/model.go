package order

import "time"

type Order struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"user_id"`
	TotalAmount  int64     `json:"total_amount"`
	Status       string    `json:"status"`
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


