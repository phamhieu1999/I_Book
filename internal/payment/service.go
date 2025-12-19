package payment

import (
	"context"
	"fmt"
	"time"

	"project1/internal/apperr"
)

type Service interface {
	Create(ctx context.Context, orderID int64, method PaymentMethod, amount int64) (*Payment, error)
	GetByID(ctx context.Context, id int64) (*Payment, error)
	GetByOrderID(ctx context.Context, orderID int64) (*Payment, error)
	Process(ctx context.Context, id int64, transactionID string) (*Payment, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, orderID int64, method PaymentMethod, amount int64) (*Payment, error) {
	// Validate method
	validMethods := map[PaymentMethod]bool{
		PaymentMethodCOD:        true,
		PaymentMethodCreditCard: true,
		PaymentMethodEWallet:   true,
	}
	if !validMethods[method] {
		return nil, apperr.New(apperr.CodeInvalidInput, "invalid payment method")
	}

	if amount <= 0 {
		return nil, apperr.New(apperr.CodeInvalidInput, "amount must be positive")
	}

	// Check if payment already exists for this order
	existing, err := s.repo.GetByOrderID(ctx, orderID)
	if err == nil && existing != nil {
		return nil, apperr.New(apperr.CodeConflict, "payment already exists for this order")
	}

	// Determine initial status based on method
	status := PaymentStatusPending
	if method == PaymentMethodCOD {
		status = PaymentStatusProcessing // COD starts as processing
	}

	p := &Payment{
		OrderID: orderID,
		Method:  method,
		Amount:  amount,
		Status:  status,
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "create payment failed", err)
	}

	// Auto-process COD (mock)
	if method == PaymentMethodCOD {
		go func() {
			time.Sleep(2 * time.Second) // Simulate processing delay
			_, _ = s.Process(context.Background(), p.ID, fmt.Sprintf("COD-%d", p.ID))
		}()
	}

	return p, nil
}

func (s *service) GetByID(ctx context.Context, id int64) (*Payment, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeNotFound, "payment not found", err)
	}
	return p, nil
}

func (s *service) GetByOrderID(ctx context.Context, orderID int64) (*Payment, error) {
	p, err := s.repo.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeNotFound, "payment not found", err)
	}
	return p, nil
}

func (s *service) Process(ctx context.Context, id int64, transactionID string) (*Payment, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeNotFound, "payment not found", err)
	}

	// Mock payment processing
	// In production, this would call actual payment gateway
	newStatus := PaymentStatusCompleted
	if p.Method == PaymentMethodCreditCard || p.Method == PaymentMethodEWallet {
		// Mock: 90% success rate for card/e-wallet
		// In production, this would be actual gateway response
		if transactionID == "" {
			transactionID = fmt.Sprintf("TXN-%d-%d", p.ID, time.Now().Unix())
		}
		// Simulate: randomly fail 10% of payments (for demo)
		// In real implementation, this would be based on gateway response
	}

	if err := s.repo.UpdateStatus(ctx, id, newStatus, transactionID); err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "update payment status failed", err)
	}

	// Get updated payment
	return s.repo.GetByID(ctx, id)
}

