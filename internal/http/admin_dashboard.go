package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AdminDashboard serves a simple HTML admin dashboard
func AdminDashboard(c *gin.Context) {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Bookstore Admin Dashboard</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container {
            max-width: 1200px;
            margin: 0 auto;
        }
        .header {
            background: white;
            padding: 30px;
            border-radius: 10px;
            box-shadow: 0 10px 30px rgba(0,0,0,0.2);
            margin-bottom: 30px;
        }
        .header h1 {
            color: #333;
            margin-bottom: 10px;
        }
        .header p {
            color: #666;
        }
        .stats {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        .stat-card {
            background: white;
            padding: 25px;
            border-radius: 10px;
            box-shadow: 0 5px 15px rgba(0,0,0,0.1);
            transition: transform 0.3s;
        }
        .stat-card:hover {
            transform: translateY(-5px);
        }
        .stat-card h3 {
            color: #666;
            font-size: 14px;
            text-transform: uppercase;
            margin-bottom: 10px;
        }
        .stat-card .value {
            font-size: 32px;
            font-weight: bold;
            color: #667eea;
        }
        .actions {
            background: white;
            padding: 30px;
            border-radius: 10px;
            box-shadow: 0 10px 30px rgba(0,0,0,0.2);
        }
        .actions h2 {
            color: #333;
            margin-bottom: 20px;
        }
        .api-list {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
            gap: 15px;
        }
        .api-item {
            border: 1px solid #e0e0e0;
            border-radius: 8px;
            padding: 15px;
            transition: all 0.3s;
        }
        .api-item:hover {
            border-color: #667eea;
            background: #f8f9ff;
        }
        .api-item .method {
            display: inline-block;
            padding: 4px 8px;
            border-radius: 4px;
            font-size: 12px;
            font-weight: bold;
            margin-right: 10px;
        }
        .method.get { background: #4caf50; color: white; }
        .method.post { background: #2196f3; color: white; }
        .method.put { background: #ff9800; color: white; }
        .method.delete { background: #f44336; color: white; }
        .api-item .path {
            font-family: monospace;
            color: #333;
            font-size: 14px;
        }
        .api-item .desc {
            color: #666;
            font-size: 12px;
            margin-top: 5px;
        }
        .footer {
            text-align: center;
            color: white;
            margin-top: 30px;
            opacity: 0.8;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>📚 Bookstore Admin Dashboard</h1>
            <p>Manage your bookstore operations</p>
        </div>

        <div class="stats">
            <div class="stat-card">
                <h3>Total Books</h3>
                <div class="value" id="totalBooks">-</div>
            </div>
            <div class="stat-card">
                <h3>Total Orders</h3>
                <div class="value" id="totalOrders">-</div>
            </div>
            <div class="stat-card">
                <h3>Total Users</h3>
                <div class="value" id="totalUsers">-</div>
            </div>
            <div class="stat-card">
                <h3>Revenue</h3>
                <div class="value" id="revenue">-</div>
            </div>
        </div>

        <div class="actions">
            <h2>🔧 Admin API Endpoints</h2>
            <div class="api-list">
                <div class="api-item">
                    <span class="method get">GET</span>
                    <span class="path">/api/v1/admin/analytics/dashboard</span>
                    <div class="desc">Get dashboard statistics</div>
                </div>
                <div class="api-item">
                    <span class="method get">GET</span>
                    <span class="path">/api/v1/admin/analytics/revenue</span>
                    <div class="desc">Get revenue statistics</div>
                </div>
                <div class="api-item">
                    <span class="method get">GET</span>
                    <span class="path">/api/v1/admin/analytics/top-books</span>
                    <div class="desc">Get top selling books</div>
                </div>
                <div class="api-item">
                    <span class="method get">GET</span>
                    <span class="path">/api/v1/admin/orders</span>
                    <div class="desc">List all orders</div>
                </div>
                <div class="api-item">
                    <span class="method put">PUT</span>
                    <span class="path">/api/v1/admin/orders/:id/status</span>
                    <div class="desc">Update order status</div>
                </div>
                <div class="api-item">
                    <span class="method get">GET</span>
                    <span class="path">/api/v1/admin/orders/export</span>
                    <div class="desc">Export orders to CSV</div>
                </div>
                <div class="api-item">
                    <span class="method post">POST</span>
                    <span class="path">/api/v1/admin/books</span>
                    <div class="desc">Create new book</div>
                </div>
                <div class="api-item">
                    <span class="method put">PUT</span>
                    <span class="path">/api/v1/admin/books/:id</span>
                    <div class="desc">Update book</div>
                </div>
                <div class="api-item">
                    <span class="method delete">DELETE</span>
                    <span class="path">/api/v1/admin/books/:id</span>
                    <div class="desc">Delete book</div>
                </div>
                <div class="api-item">
                    <span class="method get">GET</span>
                    <span class="path">/api/v1/admin/coupons</span>
                    <div class="desc">List all coupons</div>
                </div>
                <div class="api-item">
                    <span class="method post">POST</span>
                    <span class="path">/api/v1/admin/coupons</span>
                    <div class="desc">Create new coupon</div>
                </div>
                <div class="api-item">
                    <span class="method get">GET</span>
                    <span class="path">/api/v1/admin/inventory/low-stock</span>
                    <div class="desc">Check low stock items</div>
                </div>
            </div>
        </div>

        <div class="footer">
            <p>Bookstore API v1.0 | <a href="/api/v1/docs" style="color: white;">API Documentation</a></p>
        </div>
    </div>

    <script>
        // Fetch dashboard stats
        async function loadStats() {
            try {
                const token = localStorage.getItem('admin_token');
                if (!token) {
                    console.log('No admin token found. Please login first.');
                    return;
                }

                const response = await fetch('/api/v1/admin/analytics/dashboard', {
                    headers: {
                        'Authorization': 'Bearer ' + token
                    }
                });

                if (response.ok) {
                    const data = await response.json();
                    document.getElementById('totalBooks').textContent = data.total_books || '-';
                    document.getElementById('totalOrders').textContent = data.total_orders || '-';
                    document.getElementById('totalUsers').textContent = data.total_users || '-';
                    document.getElementById('revenue').textContent = data.total_revenue ? '$' + data.total_revenue.toLocaleString() : '-';
                }
            } catch (error) {
                console.error('Failed to load stats:', error);
            }
        }

        // Load stats on page load
        loadStats();
        setInterval(loadStats, 60000); // Refresh every minute
    </script>
</body>
</html>`

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

