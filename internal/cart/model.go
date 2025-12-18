package cart

type Item struct {
	BookID   int64 `json:"book_id"`
	Quantity int64 `json:"quantity"`
	Price    int64 `json:"price"`
}

type Cart struct {
	UserID int64  `json:"user_id"`
	Items  []Item `json:"items"`
}


