package cart

import (
	"context"
	"testing"

	"project1/internal/book"
)

type fakeCartRepo struct {
	lastUserID int64
	lastBookID int64
	lastQty    int64
	cart       *Cart
}

func (f *fakeCartRepo) GetCart(ctx context.Context, userID int64) (*Cart, error) {
	if f.cart != nil {
		return f.cart, nil
	}
	return &Cart{UserID: userID, Items: []Item{}}, nil
}

func (f *fakeCartRepo) AddOrUpdateItem(ctx context.Context, userID, bookID, price, qty int64) error {
	f.lastUserID = userID
	f.lastBookID = bookID
	f.lastQty = qty
	return nil
}

func (f *fakeCartRepo) Clear(ctx context.Context, userID int64) error {
	f.cart = &Cart{UserID: userID, Items: []Item{}}
	return nil
}

type fakeBookRepo struct {
	bookByID map[int64]*book.Book
}

func (f *fakeBookRepo) List(ctx context.Context) ([]book.Book, error) {
	var res []book.Book
	for _, b := range f.bookByID {
		res = append(res, *b)
	}
	return res, nil
}

func (f *fakeBookRepo) GetByID(ctx context.Context, id int64) (*book.Book, error) {
	if b, ok := f.bookByID[id]; ok {
		return b, nil
	}
	return nil, nil
}

func TestAddItem_InvalidQuantity(t *testing.T) {
	svc := NewService(&fakeCartRepo{}, &fakeBookRepo{})

	if err := svc.AddItem(context.Background(), 1, 1, 0); err == nil {
		t.Fatalf("expected error for qty <= 0, got nil")
	}
}

func TestAddItem_NotEnoughStock(t *testing.T) {
	bookRepo := &fakeBookRepo{
		bookByID: map[int64]*book.Book{
			1: {ID: 1, Stock: 1, Price: 100},
		},
	}
	svc := NewService(&fakeCartRepo{}, bookRepo)

	if err := svc.AddItem(context.Background(), 1, 1, 2); err == nil {
		t.Fatalf("expected error for not enough stock, got nil")
	}
}

func TestAddItem_Success(t *testing.T) {
	cartRepo := &fakeCartRepo{}
	bookRepo := &fakeBookRepo{
		bookByID: map[int64]*book.Book{
			1: {ID: 1, Stock: 10, Price: 100},
		},
	}
	svc := NewService(cartRepo, bookRepo)

	if err := svc.AddItem(context.Background(), 42, 1, 3); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cartRepo.lastUserID != 42 || cartRepo.lastBookID != 1 || cartRepo.lastQty != 3 {
		t.Fatalf("cart repo not called correctly, got userID=%d bookID=%d qty=%d",
			cartRepo.lastUserID, cartRepo.lastBookID, cartRepo.lastQty)
	}
}


