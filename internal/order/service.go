package order

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"project1/internal/apperr"
	"project1/internal/book"
	"project1/internal/cart"
)

type Service interface {
	Checkout(ctx context.Context, userID int64) (*OrderWithItems, error)
	GetByID(ctx context.Context, userID, orderID int64) (*OrderWithItems, error)
}

type service struct {
	db        *pgxpool.Pool
	repo      Repository
	bookRepo  book.CoreRepository
	cartRepo  cart.Repository
}

func NewService(db *pgxpool.Pool, repo Repository, bookRepo book.CoreRepository, cartRepo cart.Repository) Service {
	return &service{
		db:       db,
		repo:     repo,
		bookRepo: bookRepo,
		cartRepo: cartRepo,
	}
}

func (s *service) Checkout(ctx context.Context, userID int64) (*OrderWithItems, error) {
	c, err := s.cartRepo.GetCart(ctx, userID)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "get cart failed", err)
	}
	if len(c.Items) == 0 {
		return nil, apperr.New(apperr.CodeInvalidInput, "cart is empty")
	}

	var orderItems []Item
	var total int64

	for _, it := range c.Items {
		b, err := s.bookRepo.GetByID(ctx, it.BookID)
		if err != nil {
			return nil, apperr.Wrap(apperr.CodeInternal, "get book failed", err)
		}
		if b.Stock < it.Quantity {
			return nil, apperr.New(apperr.CodeInvalidInput, "not enough stock for book")
		}
		orderItems = append(orderItems, Item{
			BookID:   it.BookID,
			Quantity: it.Quantity,
			Price:    b.Price,
		})
		total += b.Price * it.Quantity
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) // safe even nếu commit thành công

	// trừ stock
	for _, it := range orderItems {
		ct, err := tx.Exec(ctx, `
			UPDATE books
			SET stock = stock - $1
			WHERE id = $2 AND stock >= $1
		`, it.Quantity, it.BookID)
		if err != nil {
			return nil, err
		}
		if ct.RowsAffected() == 0 {
			return nil, apperr.New(apperr.CodeInvalidInput, "not enough stock for book")
		}
	}

	o := &Order{
		UserID:      userID,
		TotalAmount: total,
		Status:      "created",
	}
	if err := s.repo.CreateOrder(ctx, tx, o, orderItems); err != nil {
		return nil, err
	}

	// clear cart
	if err := s.cartRepo.Clear(ctx, userID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &OrderWithItems{
		Order: *o,
		Items: orderItems,
	}, nil
}

func (s *service) GetByID(ctx context.Context, userID, orderID int64) (*OrderWithItems, error) {
	return s.repo.GetByID(ctx, orderID, userID)
}


