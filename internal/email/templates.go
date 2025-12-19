package email

import (
	"fmt"
	"html/template"
	"strings"
	"time"
)

type OrderConfirmationData struct {
	OrderID      int64
	UserName     string
	TotalAmount  int64
	Items        []OrderItem
	OrderDate    time.Time
	Status       string
}

type OrderItem struct {
	Title    string
	Quantity int64
	Price    int64
}

type OrderStatusUpdateData struct {
	OrderID     int64
	UserName    string
	OldStatus   string
	NewStatus   string
	UpdatedDate time.Time
}

var OrderConfirmationTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #4CAF50; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background-color: #f9f9f9; }
        .order-info { background-color: white; padding: 15px; margin: 15px 0; border-radius: 5px; }
        .item { padding: 10px; border-bottom: 1px solid #eee; }
        .total { font-size: 18px; font-weight: bold; color: #4CAF50; margin-top: 15px; }
        .footer { text-align: center; padding: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Xác nhận đơn hàng</h1>
        </div>
        <div class="content">
            <p>Xin chào {{.UserName}},</p>
            <p>Cảm ơn bạn đã đặt hàng tại Bookstore! Đơn hàng của bạn đã được xác nhận.</p>
            
            <div class="order-info">
                <h3>Thông tin đơn hàng</h3>
                <p><strong>Mã đơn hàng:</strong> #{{.OrderID}}</p>
                <p><strong>Ngày đặt:</strong> {{.OrderDate.Format "02/01/2006 15:04"}}</p>
                <p><strong>Trạng thái:</strong> {{.Status}}</p>
            </div>

            <div class="order-info">
                <h3>Chi tiết đơn hàng</h3>
                {{range .Items}}
                <div class="item">
                    <p><strong>{{.Title}}</strong></p>
                    <p>Số lượng: {{.Quantity}} x {{printf "%.0f" (div .Price 1000.0)}}K VND = {{printf "%.0f" (div (mul .Quantity .Price) 1000.0)}}K VND</p>
                </div>
                {{end}}
                <div class="total">
                    <p>Tổng tiền: {{printf "%.0f" (div .TotalAmount 1000.0)}}K VND</p>
                </div>
            </div>

            <p>Chúng tôi sẽ gửi thông báo khi đơn hàng được giao.</p>
        </div>
        <div class="footer">
            <p>Bookstore - Nơi tìm kiếm những cuốn sách hay</p>
            <p>Email này được gửi tự động, vui lòng không trả lời.</p>
        </div>
    </div>
</body>
</html>
`

var OrderStatusUpdateTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #2196F3; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background-color: #f9f9f9; }
        .status-info { background-color: white; padding: 15px; margin: 15px 0; border-radius: 5px; }
        .status-badge { display: inline-block; padding: 5px 15px; border-radius: 20px; font-weight: bold; }
        .status-{{.NewStatus}} { background-color: #4CAF50; color: white; }
        .footer { text-align: center; padding: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Cập nhật trạng thái đơn hàng</h1>
        </div>
        <div class="content">
            <p>Xin chào {{.UserName}},</p>
            <p>Đơn hàng của bạn đã được cập nhật trạng thái.</p>
            
            <div class="status-info">
                <h3>Thông tin đơn hàng</h3>
                <p><strong>Mã đơn hàng:</strong> #{{.OrderID}}</p>
                <p><strong>Trạng thái cũ:</strong> {{.OldStatus}}</p>
                <p><strong>Trạng thái mới:</strong> <span class="status-badge status-{{.NewStatus}}">{{.NewStatus}}</span></p>
                <p><strong>Cập nhật lúc:</strong> {{.UpdatedDate.Format "02/01/2006 15:04"}}</p>
            </div>

            <p>Bạn có thể theo dõi đơn hàng tại trang web của chúng tôi.</p>
        </div>
        <div class="footer">
            <p>Bookstore - Nơi tìm kiếm những cuốn sách hay</p>
            <p>Email này được gửi tự động, vui lòng không trả lời.</p>
        </div>
    </div>
</body>
</html>
`

func RenderOrderConfirmation(data OrderConfirmationData) (string, error) {
	tmpl, err := template.New("order_confirmation").Funcs(template.FuncMap{
		"div": func(a, b float64) float64 { return a / b },
		"mul": func(a, b int64) int64 { return a * b },
	}).Parse(OrderConfirmationTemplate)
	if err != nil {
		return "", fmt.Errorf("parse template failed: %w", err)
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template failed: %w", err)
	}
	return buf.String(), nil
}

func RenderOrderStatusUpdate(data OrderStatusUpdateData) (string, error) {
	tmpl, err := template.New("order_status_update").Parse(OrderStatusUpdateTemplate)
	if err != nil {
		return "", fmt.Errorf("parse template failed: %w", err)
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template failed: %w", err)
	}
	return buf.String(), nil
}

