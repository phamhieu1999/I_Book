package wishlist

import (
	"time"

	"project1/internal/book"
)

type Item struct {
	UserID    int64     `json:"user_id"`
	BookID    int64     `json:"book_id"`
	CreatedAt time.Time `json:"created_at"`
}

type ItemWithBook struct {
	Item
	Book book.Book `json:"book"`
}



