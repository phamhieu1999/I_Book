package inventory

import (
	"context"
	"log"

	"project1/internal/apperr"
	"project1/internal/book"
	"project1/internal/notification"
)

type Service interface {
	CheckLowStock(ctx context.Context, threshold int64) ([]LowStockAlert, error)
	AutoDisableOutOfStock(ctx context.Context) (int, error)
}

type service struct {
	bookRepo        book.CoreRepository
	notificationSvc notification.Service
}

func NewService(bookRepo book.CoreRepository, notificationSvc notification.Service) Service {
	return &service{
		bookRepo:        bookRepo,
		notificationSvc: notificationSvc,
	}
}

type LowStockAlert struct {
	BookID    int64  `json:"book_id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Stock     int64  `json:"stock"`
	Threshold int64  `json:"threshold"`
}

func (s *service) CheckLowStock(ctx context.Context, threshold int64) ([]LowStockAlert, error) {
	// Get all books (no filter)
	books, err := s.bookRepo.List(ctx, book.ListOptions{})
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "list books failed", err)
	}

	var alerts []LowStockAlert
	for _, b := range books {
		if b.Stock <= threshold {
			alerts = append(alerts, LowStockAlert{
				BookID:    b.ID,
				Title:     b.Title,
				Author:    b.Author,
				Stock:     b.Stock,
				Threshold: threshold,
			})
		}
	}

	// Send notification to admin if there are alerts
	if len(alerts) > 0 && s.notificationSvc != nil {
		go func() {
			log.Printf("[INVENTORY] Low stock alert: %d books below threshold %d", len(alerts), threshold)
			// In production, send email to admin
			// _ = s.notificationSvc.SendLowStockAlert(context.Background(), alerts)
		}()
	}

	return alerts, nil
}

func (s *service) AutoDisableOutOfStock(ctx context.Context) (int, error) {
	// Get all books (no filter)
	books, err := s.bookRepo.List(ctx, book.ListOptions{})
	if err != nil {
		return 0, apperr.Wrap(apperr.CodeInternal, "list books failed", err)
	}

	disabledCount := 0
	for _, b := range books {
		if b.Stock <= 0 {
			// In production, would have a field like `available` or `status` in books table
			// For now, we just log
			log.Printf("[INVENTORY] Book %d (%s) is out of stock", b.ID, b.Title)
			disabledCount++
		}
	}

	return disabledCount, nil
}

