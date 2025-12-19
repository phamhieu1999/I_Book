package analytics

import (
	"context"
	"time"

	"project1/internal/apperr"
)

type Service interface {
	GetRevenueStats(ctx context.Context, period string) (*RevenueStats, error)
	GetTopBooks(ctx context.Context, limit int, startDate, endDate *time.Time) ([]TopBook, error)
	GetDashboardStats(ctx context.Context) (*DashboardStats, error)
}

type service struct {
	repo  Repository
	cache AnalyticsCache
}

func NewService(repo Repository, cache AnalyticsCache) Service {
	return &service{
		repo:  repo,
		cache: cache,
	}
}

type RevenueStats struct {
	TotalRevenue    int64           `json:"total_revenue"`
	OrderCount      int64           `json:"order_count"`
	AverageOrder    int64           `json:"average_order"`
	DailyBreakdown  []DailyRevenue  `json:"daily_breakdown,omitempty"`
	WeeklyBreakdown []WeeklyRevenue `json:"weekly_breakdown,omitempty"`
	MonthlyBreakdown []MonthlyRevenue `json:"monthly_breakdown,omitempty"`
}

type DailyRevenue struct {
	Date   string `json:"date"`   // YYYY-MM-DD
	Revenue int64 `json:"revenue"`
	Orders int64  `json:"orders"`
}

type WeeklyRevenue struct {
	Week   string `json:"week"`   // YYYY-WW
	Revenue int64 `json:"revenue"`
	Orders int64  `json:"orders"`
}

type MonthlyRevenue struct {
	Month   string `json:"month"`   // YYYY-MM
	Revenue int64  `json:"revenue"`
	Orders int64  `json:"orders"`
}

type TopBook struct {
	BookID    int64  `json:"book_id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Quantity  int64  `json:"quantity"`
	Revenue   int64  `json:"revenue"`
}

type DashboardStats struct {
	TotalRevenue      int64   `json:"total_revenue"`
	TotalOrders       int64   `json:"total_orders"`
	TotalUsers        int64   `json:"total_users"`
	NewUsersToday     int64   `json:"new_users_today"`
	NewOrdersToday    int64   `json:"new_orders_today"`
	RevenueToday      int64   `json:"revenue_today"`
	TopBooks          []TopBook `json:"top_books"`
}

func (s *service) GetRevenueStats(ctx context.Context, period string) (*RevenueStats, error) {
	validPeriods := map[string]bool{
		"day":    true,
		"week":   true,
		"month":  true,
		"all":    true,
	}
	if !validPeriods[period] {
		return nil, apperr.New(apperr.CodeInvalidInput, "period must be 'day', 'week', 'month', or 'all'")
	}

	// Try cache first
	if s.cache != nil {
		if stats, err := s.cache.GetRevenueStats(ctx, period); err == nil && stats != nil {
			return stats, nil
		}
	}

	stats, err := s.repo.GetRevenueStats(ctx, period)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "get revenue stats failed", err)
	}

	// Cache the result
	if s.cache != nil {
		_ = s.cache.SetRevenueStats(ctx, period, stats)
	}

	return stats, nil
}

func (s *service) GetTopBooks(ctx context.Context, limit int, startDate, endDate *time.Time) ([]TopBook, error) {
	if limit <= 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Only cache if no date filter (most common case)
	if s.cache != nil && startDate == nil && endDate == nil {
		if books, err := s.cache.GetTopBooks(ctx, limit); err == nil && books != nil {
			return books, nil
		}
	}

	books, err := s.repo.GetTopBooks(ctx, limit, startDate, endDate)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "get top books failed", err)
	}

	// Cache the result (only if no date filter)
	if s.cache != nil && startDate == nil && endDate == nil {
		_ = s.cache.SetTopBooks(ctx, limit, books)
	}

	return books, nil
}

func (s *service) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	// Try cache first
	if s.cache != nil {
		if stats, err := s.cache.GetDashboardStats(ctx); err == nil && stats != nil {
			return stats, nil
		}
	}

	stats, err := s.repo.GetDashboardStats(ctx)
	if err != nil {
		return nil, apperr.Wrap(apperr.CodeInternal, "get dashboard stats failed", err)
	}

	// Cache the result
	if s.cache != nil {
		_ = s.cache.SetDashboardStats(ctx, stats)
	}

	return stats, nil
}

