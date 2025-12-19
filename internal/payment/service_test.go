package payment

import (
	"context"
	"testing"
	"time"

	"project1/internal/apperr"
)

type fakePaymentRepo struct {
	payments map[int64]*Payment
	paymentsByOrderID map[int64]*Payment
	nextID   int64
	createErr error
	getErr   error
	updateErr error
}

func (f *fakePaymentRepo) Create(ctx context.Context, p *Payment) error {
	if f.createErr != nil {
		return f.createErr
	}
	if f.payments == nil {
		f.payments = make(map[int64]*Payment)
		f.paymentsByOrderID = make(map[int64]*Payment)
	}
	f.nextID++
	p.ID = f.nextID
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	f.payments[p.ID] = p
	f.paymentsByOrderID[p.OrderID] = p
	return nil
}

func (f *fakePaymentRepo) GetByID(ctx context.Context, id int64) (*Payment, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.payments == nil {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	p, ok := f.payments[id]
	if !ok {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	return p, nil
}

func (f *fakePaymentRepo) GetByOrderID(ctx context.Context, orderID int64) (*Payment, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.paymentsByOrderID == nil {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	p, ok := f.paymentsByOrderID[orderID]
	if !ok {
		return nil, apperr.New(apperr.CodeNotFound, "not found")
	}
	return p, nil
}

func (f *fakePaymentRepo) UpdateStatus(ctx context.Context, id int64, status PaymentStatus, transactionID string) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	if f.payments == nil {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	p, ok := f.payments[id]
	if !ok {
		return apperr.New(apperr.CodeNotFound, "not found")
	}
	p.Status = status
	if transactionID != "" {
		p.TransactionID = transactionID
	}
	p.UpdatedAt = time.Now()
	return nil
}

func TestCreatePayment_Success(t *testing.T) {
	repo := &fakePaymentRepo{}
	svc := NewService(repo)

	p, err := svc.Create(context.Background(), 1, PaymentMethodCOD, 100000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.ID == 0 {
		t.Fatal("expected payment ID to be set")
	}
	if p.Status != PaymentStatusProcessing {
		t.Fatalf("expected status processing for COD, got %s", p.Status)
	}
}

func TestCreatePayment_InvalidMethod(t *testing.T) {
	repo := &fakePaymentRepo{}
	svc := NewService(repo)

	_, err := svc.Create(context.Background(), 1, PaymentMethod("invalid"), 100000)
	if err == nil {
		t.Fatal("expected error for invalid payment method")
	}
}

func TestCreatePayment_NegativeAmount(t *testing.T) {
	repo := &fakePaymentRepo{}
	svc := NewService(repo)

	_, err := svc.Create(context.Background(), 1, PaymentMethodCOD, -1000)
	if err == nil {
		t.Fatal("expected error for negative amount")
	}
}

func TestCreatePayment_Duplicate(t *testing.T) {
	repo := &fakePaymentRepo{}
	svc := NewService(repo)

	// Create first payment
	_, err := svc.Create(context.Background(), 1, PaymentMethodCOD, 100000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Try to create duplicate
	_, err = svc.Create(context.Background(), 1, PaymentMethodCreditCard, 100000)
	if err == nil {
		t.Fatal("expected error for duplicate payment")
	}
	if !apperr.IsCode(err, apperr.CodeConflict) {
		t.Fatalf("expected conflict error, got %v", err)
	}
}

func TestGetByOrderID_Success(t *testing.T) {
	repo := &fakePaymentRepo{}
	svc := NewService(repo)

	// Create payment
	_, err := svc.Create(context.Background(), 1, PaymentMethodCOD, 100000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Get by order ID
	p, err := svc.GetByOrderID(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.OrderID != 1 {
		t.Fatalf("expected order ID 1, got %d", p.OrderID)
	}
}

func TestGetByOrderID_NotFound(t *testing.T) {
	repo := &fakePaymentRepo{}
	svc := NewService(repo)

	_, err := svc.GetByOrderID(context.Background(), 999)
	if err == nil {
		t.Fatal("expected error for non-existent payment")
	}
}

