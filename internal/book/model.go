package book

import "time"

type Book struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Price     int64     `json:"price"`
	Stock     int64     `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
}

type BookDetail struct {
	BookID      int64    `bson:"book_id" json:"book_id"`
	Description string   `bson:"description" json:"description"`
	Tags        []string `bson:"tags" json:"tags"`
}

type BookWithDetail struct {
	Book
	Detail        *BookDetail `json:"detail,omitempty"`
	ReviewSummary *ReviewSummary `json:"review_summary,omitempty"`
}

type ReviewSummary struct {
	Average float64 `json:"average"`
	Count   int64   `json:"count"`
}

// ListOptions dùng cho search/filter sách.
type ListOptions struct {
	Query    string
	MinPrice int64
	MaxPrice int64
	Sort     string
	Page     int
	PageSize int
}



