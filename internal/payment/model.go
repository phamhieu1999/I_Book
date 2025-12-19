package payment

import "time"

type PaymentMethod string

const (
	PaymentMethodCOD         PaymentMethod = "cod"          // Cash on delivery
	PaymentMethodCreditCard  PaymentMethod = "credit_card"
	PaymentMethodEWallet     PaymentMethod = "e_wallet"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusCompleted PaymentStatus = "completed"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusCancelled PaymentStatus = "cancelled"
)

type Payment struct {
	ID            int64         `json:"id"`
	OrderID       int64         `json:"order_id"`
	Method        PaymentMethod `json:"method"`
	Amount        int64         `json:"amount"`
	Status        PaymentStatus `json:"status"`
	TransactionID string        `json:"transaction_id,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

type CreatePaymentRequest struct {
	OrderID int64         `json:"order_id" binding:"required"`
	Method  PaymentMethod `json:"method" binding:"required"`
	Amount  int64         `json:"amount" binding:"required"`
}

type ProcessPaymentRequest struct {
	PaymentID     int64  `json:"payment_id" binding:"required"`
	TransactionID string `json:"transaction_id,omitempty"`
}

