package review

import "time"

type Review struct {
	ID        string    `json:"id" bson:"_id,omitempty"`
	BookID    int64     `json:"book_id" bson:"book_id"`
	UserID    int64     `json:"user_id" bson:"user_id"`
	Rating    int       `json:"rating" bson:"rating"`
	Content   string    `json:"content" bson:"content"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
}

type Summary struct {
	Average float64 `json:"average"`
	Count   int64   `json:"count"`
}


