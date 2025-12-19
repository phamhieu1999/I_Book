package order

import (
	"context"
	"strconv"
	"time"

	"project1/internal/apperr"
	"project1/internal/notification"
	"project1/internal/user"
)

type AdminService interface {
	List(ctx context.Context, opts AdminListOptions) (*AdminListResponse, error)
	GetByID(ctx context.Context, id int64) (*OrderWithItems, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
	ExportCSV(ctx context.Context, opts AdminListOptions) ([][]string, error)
}

type adminService struct {
	repo            Repository
	userRepo        user.Repository
	notificationSvc notification.Service
}

func NewAdminService(repo Repository, userRepo user.Repository, notificationSvc notification.Service) AdminService {
	return &adminService{
		repo:            repo,
		userRepo:        userRepo,
		notificationSvc: notificationSvc,
	}
}

func (s *adminService) List(ctx context.Context, opts AdminListOptions) (*AdminListResponse, error) {
	if opts.Limit <= 0 {
		opts.Limit = 20
	}
	if opts.Limit > 100 {
		opts.Limit = 100
	}

	orders, total, err := s.repo.ListAll(ctx, opts)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "list orders failed", err)
	}

	return &AdminListResponse{
		Orders: orders,
		Total:  total,
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}, nil
}

func (s *adminService) GetByID(ctx context.Context, id int64) (*OrderWithItems, error) {
	order, err := s.repo.GetByIDAdmin(ctx, id)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeNotFound, "order not found", err)
	}
	return order, nil
}

func (s *adminService) UpdateStatus(ctx context.Context, id int64, status string) error {
	// Validate status
	validStatuses := map[string]bool{
		"created":    true,
		"processing": true,
		"shipped":    true,
		"delivered":  true,
		"cancelled":  true,
	}
	if !validStatuses[status] {
		return apperr.New(apperr.CodeInvalidInput, "invalid status")
	}

	// Check if order exists
	order, err := s.repo.GetByIDAdmin(ctx, id)
	if err != nil {
		return apperr.Wrap(apperr.CodeNotFound, "order not found", err)
	}

	if err := s.repo.UpdateStatus(ctx, id, status); err != nil {
		return apperr.Wrap(apperr.CodeInternal, "update order status failed", err)
	}

	// Send notification (async, best-effort)
	if s.userRepo != nil && s.notificationSvc != nil {
		go func() {
			u, err := s.userRepo.GetByID(context.Background(), order.UserID)
			if err == nil && u != nil {
				_ = s.notificationSvc.SendOrderStatusUpdate(context.Background(), u.Email, order.ID, status)
			}
		}()
	}

	return nil
}

func (s *adminService) ExportCSV(ctx context.Context, opts AdminListOptions) ([][]string, error) {
	// Get all orders (no limit for export)
	opts.Limit = 10000
	opts.Offset = 0

	orders, _, err := s.repo.ListAll(ctx, opts)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "export orders failed", err)
	}

	// CSV header
	result := [][]string{
		{"ID", "User ID", "Total Amount", "Status", "Coupon Code", "Created At", "Items Count"},
	}

	// CSV rows
	for _, o := range orders {
		result = append(result, []string{
			timeToString(o.ID),
			timeToString(o.UserID),
			timeToString(o.TotalAmount),
			o.Status,
			stringPtrToString(o.CouponCode),
			o.CreatedAt.Format(time.RFC3339),
			timeToString(int64(len(o.Items))),
		})
	}

	return result, nil
}

func timeToString(v interface{}) string {
	switch val := v.(type) {
	case int64:
		return strconv.FormatInt(val, 10)
	case int:
		return strconv.Itoa(val)
	default:
		return ""
	}
}

func stringPtrToString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

