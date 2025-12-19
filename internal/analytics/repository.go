package analytics

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetRevenueStats(ctx context.Context, period string) (*RevenueStats, error)
	GetTopBooks(ctx context.Context, limit int, startDate, endDate *time.Time) ([]TopBook, error)
	GetDashboardStats(ctx context.Context) (*DashboardStats, error)
}

type postgresRepo struct {
	db *pgxpool.Pool
}

func NewPostgresRepo(db *pgxpool.Pool) Repository {
	return &postgresRepo{db: db}
}

func (r *postgresRepo) GetRevenueStats(ctx context.Context, period string) (*RevenueStats, error) {
	stats := &RevenueStats{}

	// Base query for total stats
	var query string
	var args []interface{}

	switch period {
	case "day":
		query = `
			SELECT 
				COALESCE(SUM(total_amount), 0) as total_revenue,
				COUNT(*) as order_count
			FROM orders
			WHERE created_at >= CURRENT_DATE
		`
	case "week":
		query = `
			SELECT 
				COALESCE(SUM(total_amount), 0) as total_revenue,
				COUNT(*) as order_count
			FROM orders
			WHERE created_at >= DATE_TRUNC('week', CURRENT_DATE)
		`
	case "month":
		query = `
			SELECT 
				COALESCE(SUM(total_amount), 0) as total_revenue,
				COUNT(*) as order_count
			FROM orders
			WHERE created_at >= DATE_TRUNC('month', CURRENT_DATE)
		`
	case "all":
		query = `
			SELECT 
				COALESCE(SUM(total_amount), 0) as total_revenue,
				COUNT(*) as order_count
			FROM orders
		`
	}

	err := r.db.QueryRow(ctx, query, args...).Scan(&stats.TotalRevenue, &stats.OrderCount)
	if err != nil {
		return nil, err
	}

	if stats.OrderCount > 0 {
		stats.AverageOrder = stats.TotalRevenue / stats.OrderCount
	}

	// Get breakdown based on period
	switch period {
	case "day":
		stats.DailyBreakdown, err = r.getDailyBreakdown(ctx, 30) // last 30 days
	case "week":
		stats.WeeklyBreakdown, err = r.getWeeklyBreakdown(ctx, 12) // last 12 weeks
	case "month":
		stats.MonthlyBreakdown, err = r.getMonthlyBreakdown(ctx, 12) // last 12 months
	}
	if err != nil {
		return nil, err
	}

	return stats, nil
}

func (r *postgresRepo) getDailyBreakdown(ctx context.Context, days int) ([]DailyRevenue, error) {
	query := `
		SELECT 
			DATE(created_at) as date,
			COALESCE(SUM(total_amount), 0) as revenue,
			COUNT(*) as orders
		FROM orders
		WHERE created_at >= CURRENT_DATE - $1 * INTERVAL '1 day'
		GROUP BY DATE(created_at)
		ORDER BY date DESC
	`
	rows, err := r.db.Query(ctx, query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var breakdown []DailyRevenue
	for rows.Next() {
		var dr DailyRevenue
		var date time.Time
		if err := rows.Scan(&date, &dr.Revenue, &dr.Orders); err != nil {
			return nil, err
		}
		dr.Date = date.Format("2006-01-02")
		breakdown = append(breakdown, dr)
	}
	return breakdown, rows.Err()
}

func (r *postgresRepo) getWeeklyBreakdown(ctx context.Context, weeks int) ([]WeeklyRevenue, error) {
	query := `
		SELECT 
			TO_CHAR(DATE_TRUNC('week', created_at), 'IYYY-IW') as week,
			COALESCE(SUM(total_amount), 0) as revenue,
			COUNT(*) as orders
		FROM orders
		WHERE created_at >= DATE_TRUNC('week', CURRENT_DATE) - $1 * INTERVAL '1 week'
		GROUP BY DATE_TRUNC('week', created_at)
		ORDER BY week DESC
	`
	rows, err := r.db.Query(ctx, query, weeks)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var breakdown []WeeklyRevenue
	for rows.Next() {
		var wr WeeklyRevenue
		if err := rows.Scan(&wr.Week, &wr.Revenue, &wr.Orders); err != nil {
			return nil, err
		}
		breakdown = append(breakdown, wr)
	}
	return breakdown, rows.Err()
}

func (r *postgresRepo) getMonthlyBreakdown(ctx context.Context, months int) ([]MonthlyRevenue, error) {
	query := `
		SELECT 
			TO_CHAR(DATE_TRUNC('month', created_at), 'YYYY-MM') as month,
			COALESCE(SUM(total_amount), 0) as revenue,
			COUNT(*) as orders
		FROM orders
		WHERE created_at >= DATE_TRUNC('month', CURRENT_DATE) - $1 * INTERVAL '1 month'
		GROUP BY DATE_TRUNC('month', created_at)
		ORDER BY month DESC
	`
	rows, err := r.db.Query(ctx, query, months)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var breakdown []MonthlyRevenue
	for rows.Next() {
		var mr MonthlyRevenue
		if err := rows.Scan(&mr.Month, &mr.Revenue, &mr.Orders); err != nil {
			return nil, err
		}
		breakdown = append(breakdown, mr)
	}
	return breakdown, rows.Err()
}

func (r *postgresRepo) GetTopBooks(ctx context.Context, limit int, startDate, endDate *time.Time) ([]TopBook, error) {
	query := `
		SELECT 
			oi.book_id,
			b.title,
			b.author,
			SUM(oi.quantity) as total_quantity,
			SUM(oi.quantity * oi.price) as total_revenue
		FROM order_items oi
		JOIN orders o ON oi.order_id = o.id
		JOIN books b ON oi.book_id = b.id
		WHERE 1=1
	`
	var args []interface{}
	argIdx := 1

	if startDate != nil {
		query += fmt.Sprintf(" AND o.created_at >= $%d", argIdx)
		args = append(args, *startDate)
		argIdx++
	}
	if endDate != nil {
		query += fmt.Sprintf(" AND o.created_at <= $%d", argIdx)
		args = append(args, *endDate)
		argIdx++
	}

	query += `
		GROUP BY oi.book_id, b.title, b.author
		ORDER BY total_quantity DESC
		LIMIT $` + strconv.Itoa(argIdx)
	args = append(args, limit)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []TopBook
	for rows.Next() {
		var tb TopBook
		if err := rows.Scan(&tb.BookID, &tb.Title, &tb.Author, &tb.Quantity, &tb.Revenue); err != nil {
			return nil, err
		}
		books = append(books, tb)
	}
	return books, rows.Err()
}

func (r *postgresRepo) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	stats := &DashboardStats{}

	// Total revenue
	err := r.db.QueryRow(ctx, `SELECT COALESCE(SUM(total_amount), 0) FROM orders`).Scan(&stats.TotalRevenue)
	if err != nil {
		return nil, err
	}

	// Total orders
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM orders`).Scan(&stats.TotalOrders)
	if err != nil {
		return nil, err
	}

	// Total users
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&stats.TotalUsers)
	if err != nil {
		return nil, err
	}

	// New users today
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(*) 
		FROM users 
		WHERE created_at >= CURRENT_DATE
	`).Scan(&stats.NewUsersToday)
	if err != nil {
		return nil, err
	}

	// New orders today
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(*), COALESCE(SUM(total_amount), 0)
		FROM orders 
		WHERE created_at >= CURRENT_DATE
	`).Scan(&stats.NewOrdersToday, &stats.RevenueToday)
	if err != nil {
		return nil, err
	}

	// Top 5 books
	topBooks, err := r.GetTopBooks(ctx, 5, nil, nil)
	if err != nil {
		return nil, err
	}
	stats.TopBooks = topBooks

	return stats, nil
}

