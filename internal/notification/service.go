package notification

import (
	"context"
	"log"
)

type Service interface {
	SendOrderConfirmation(ctx context.Context, userEmail string, orderID int64, totalAmount int64) error
	SendOrderStatusUpdate(ctx context.Context, userEmail string, orderID int64, status string) error
}

type service struct {
	// Trong production, có thể inject email client, SMS gateway, etc.
}

func NewService() Service {
	return &service{}
}

func (s *service) SendOrderConfirmation(ctx context.Context, userEmail string, orderID int64, totalAmount int64) error {
	// Mock implementation - trong production sẽ gọi email service thật
	// Ví dụ: SendGrid, AWS SES, Mailgun, etc.
	log.Printf("[NOTIFICATION] Sending order confirmation email to %s: Order #%d, Total: %d VND", userEmail, orderID, totalAmount)
	
	// Mock: giả lập gửi email thành công
	// Trong production:
	// - Validate email format
	// - Call email service API
	// - Handle retry logic
	// - Log success/failure
	
	return nil
}

func (s *service) SendOrderStatusUpdate(ctx context.Context, userEmail string, orderID int64, status string) error {
	// Mock implementation - trong production sẽ gọi email service thật
	log.Printf("[NOTIFICATION] Sending order status update email to %s: Order #%d, Status: %s", userEmail, orderID, status)
	
	// Mock: giả lập gửi email thành công
	return nil
}

