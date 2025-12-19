package order

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"project1/internal/apperr"
	"project1/internal/book"
	"project1/internal/cart"
	"project1/internal/coupon"
	"project1/internal/notification"
	"project1/internal/user"
)

type Service interface {
	Checkout(ctx context.Context, userID int64, couponCode string) (*OrderWithItems, error)
	GetByID(ctx context.Context, userID, orderID int64) (*OrderWithItems, error)
	List(ctx context.Context, userID int64, cursor *string, limit int) (*OrderListResponse, error)
	Cancel(ctx context.Context, userID, orderID int64) error
}

type service struct {
	db              *pgxpool.Pool
	repo            Repository
	bookRepo        book.CoreRepository
	cartRepo        cart.Repository
	couponSvc       CouponService
	userRepo        user.Repository
	notificationSvc notification.Service
}

type CouponService interface {
	ValidateAndApply(ctx context.Context, code string, orderTotal int64) (discountAmount int64, coupon interface{}, err error)
	IncrementUsage(ctx context.Context, code string) error
}

// CouponServiceAdapter adapts coupon.Service to order.CouponService
type CouponServiceAdapter struct {
	Svc coupon.Service
}

func (a *CouponServiceAdapter) ValidateAndApply(ctx context.Context, code string, orderTotal int64) (int64, interface{}, error) {
	discount, c, err := a.Svc.ValidateAndApply(ctx, code, orderTotal)
	return discount, c, err
}

func (a *CouponServiceAdapter) IncrementUsage(ctx context.Context, code string) error {
	return a.Svc.IncrementUsage(ctx, code)
}

func NewService(db *pgxpool.Pool, repo Repository, bookRepo book.CoreRepository, cartRepo cart.Repository, couponSvc CouponService, userRepo user.Repository, notificationSvc notification.Service) Service {
	return &service{
		db:              db,
		repo:            repo,
		bookRepo:        bookRepo,
		cartRepo:        cartRepo,
		couponSvc:       couponSvc,
		userRepo:        userRepo,
		notificationSvc: notificationSvc,
	}
}

func (s *service) Checkout(ctx context.Context, userID int64, couponCode string) (*OrderWithItems, error) {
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

	// Apply coupon if provided
	var finalTotal = total
	var couponCodePtr *string
	if couponCode != "" && s.couponSvc != nil {
		discount, _, err := s.couponSvc.ValidateAndApply(ctx, couponCode, total)
		if err != nil {
			return nil, err
		}
		if discount > 0 {
			finalTotal = total - discount
			if finalTotal < 0 {
				finalTotal = 0
			}
			couponCodePtr = &couponCode
		}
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
		TotalAmount: finalTotal,
		Status:      "created",
		CouponCode:  couponCodePtr,
	}
	if err := s.repo.CreateOrder(ctx, tx, o, orderItems); err != nil {
		return nil, err
	}

	// Increment coupon usage if applied
	if couponCode != "" && s.couponSvc != nil {
		// Note: increment usage sau khi order đã tạo thành công
		// Có thể làm trong transaction hoặc sau commit tùy business logic
		// Ở đây mình làm sau commit để đơn giản
	}

	// clear cart
	if err := s.cartRepo.Clear(ctx, userID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// Increment coupon usage after commit
	if couponCode != "" && s.couponSvc != nil {
		_ = s.couponSvc.IncrementUsage(ctx, couponCode) // best-effort, không fail order nếu lỗi
	}

	// Send notification (async, best-effort)
	if s.userRepo != nil && s.notificationSvc != nil {
		go func() {
			u, err := s.userRepo.GetByID(context.Background(), userID)
			if err == nil && u != nil {
				_ = s.notificationSvc.SendOrderConfirmation(context.Background(), u.Email, o.ID, o.TotalAmount)
			}
		}()
	}

	return &OrderWithItems{
		Order: *o,
		Items: orderItems,
	}, nil
}

func (s *service) GetByID(ctx context.Context, userID, orderID int64) (*OrderWithItems, error) {
	return s.repo.GetByID(ctx, orderID, userID)
}

func (s *service) List(ctx context.Context, userID int64, cursor *string, limit int) (*OrderListResponse, error) {
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var cursorTime *time.Time
	if cursor != nil && *cursor != "" {
		t, err := time.Parse(time.RFC3339, *cursor)
		if err != nil {
			return nil, apperr.New(apperr.CodeInvalidInput, "invalid cursor format")
		}
		cursorTime = &t
	}

	orders, err := s.repo.ListByUser(ctx, userID, cursorTime, limit)
	if err != nil {
		return nil, err
	}

	hasMore := len(orders) > limit
	if hasMore {
		orders = orders[:limit] // Bỏ item thừa
	}

	var nextCursor *string
	if hasMore && len(orders) > 0 {
		lastCreatedAt := orders[len(orders)-1].CreatedAt.Format(time.RFC3339)
		nextCursor = &lastCreatedAt
	}

	return &OrderListResponse{
		Orders:    orders,
		NextCursor: nextCursor,
		HasMore:   hasMore,
	}, nil
}

// Cancel cancels an order if it's within 24 hours and not already cancelled/shipped
func (s *service) Cancel(ctx context.Context, userID, orderID int64) error {
	// Get order to verify ownership and status
	order, err := s.repo.GetByID(ctx, orderID, userID)
	if err != nil {
		return apperr.Wrap(apperr.CodeNotFound, "order not found", err)
	}

	// Check if order can be cancelled
	if order.Status == "cancelled" {
		return apperr.New(apperr.CodeInvalidInput, "order is already cancelled")
	}
	if order.Status == "shipped" || order.Status == "delivered" {
		return apperr.New(apperr.CodeInvalidInput, "cannot cancel order that has been shipped")
	}

	// Check if order is within 24 hours
	timeSinceOrder := time.Since(order.CreatedAt)
	if timeSinceOrder > 24*time.Hour {
		return apperr.New(apperr.CodeInvalidInput, "order can only be cancelled within 24 hours")
	}

	// Get order items to restore stock
	items, err := s.repo.GetItemsByOrderID(ctx, orderID)
	if err != nil {
		return apperr.Wrap(apperr.CodeInternal, "failed to get order items", err)
	}

	// Start transaction
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return apperr.Wrap(apperr.CodeInternal, "failed to start transaction", err)
	}
	defer tx.Rollback(ctx)

	// Restore stock
	if err := s.repo.RestoreStock(ctx, tx, items); err != nil {
		return apperr.Wrap(apperr.CodeInternal, "failed to restore stock", err)
	}

	// Update order status
	if err := s.repo.UpdateStatus(ctx, orderID, "cancelled"); err != nil {
		return apperr.Wrap(apperr.CodeInternal, "failed to update order status", err)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return apperr.Wrap(apperr.CodeInternal, "failed to commit transaction", err)
	}

	// Send notification (async, best-effort)
	if s.userRepo != nil && s.notificationSvc != nil {
		go func() {
			u, err := s.userRepo.GetByID(context.Background(), userID)
			if err == nil && u != nil {
				_ = s.notificationSvc.SendOrderStatusUpdate(context.Background(), u.Email, orderID, "cancelled")
			}
		}()
	}

	return nil
}


