package order

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"project1/internal/book"
	"project1/internal/cart"
)

type fakeCartRepo struct {
	cart *cart.Cart
}

func (f *fakeCartRepo) GetCart(ctx context.Context, userID int64) (*cart.Cart, error) {
	if f.cart != nil {
		return f.cart, nil
	}
	return &cart.Cart{UserID: userID, Items: []cart.Item{}}, nil
}

func (f *fakeCartRepo) AddOrUpdateItem(ctx context.Context, userID, bookID, price, qty int64) error {
	return nil
}

func (f *fakeCartRepo) Clear(ctx context.Context, userID int64) error {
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

type fakeOrderRepo struct {
	lastOrder *Order
	lastItems []Item
}

func (f *fakeOrderRepo) CreateOrder(ctx context.Context, tx pgx.Tx, o *Order, items []Item) error {
	f.lastOrder = o
	f.lastItems = items
	return nil
}

func (f *fakeOrderRepo) GetByID(ctx context.Context, id, userID int64) (*OrderWithItems, error) {
	return nil, nil
}

type fakePool struct{}

func (p *fakePool) Begin(ctx context.Context) (pgx.Tx, error) {
	return &fakeTx{}, nil
}

// implement minimal pgx.Tx
type fakeTx struct{}

func (t *fakeTx) Commit(ctx context.Context) error                               { return nil }
func (t *fakeTx) Rollback(ctx context.Context) error                            { return nil }
func (t *fakeTx) CopyFrom(context.Context, pgx.Identifier, []string, pgx.CopyFromSource) (int64, error) {
	return 0, nil
}
func (t *fakeTx) SendBatch(context.Context, *pgx.Batch) pgx.BatchResults        { return pgx.BatchResults{} }
func (t *fakeTx) LargeObjects() pgx.LargeObjects                                { return pgx.LargeObjects{} }
func (t *fakeTx) Exec(ctx context.Context, sql string, arguments ...interface{}) (pgx.CommandTag, error) {
	return pgx.CommandTag{}, nil
}
func (t *fakeTx) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	return nil, nil
}
func (t *fakeTx) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	return nil
}

func TestCheckout_EmptyCart(t *testing.T) {
	db := &pgxpool.Pool{} // not used in this test, tx is faked
	orderRepo := &fakeOrderRepo{}
	bookRepo := &fakeBookRepo{}
	cartRepo := &fakeCartRepo{cart: &cart.Cart{UserID: 1, Items: []cart.Item{}}}

	svc := NewService(db, orderRepo, bookRepo, cartRepo)

	if _, err := svc.Checkout(context.Background(), 1); err == nil {
		t.Fatalf("expected error for empty cart, got nil")
	}
}


