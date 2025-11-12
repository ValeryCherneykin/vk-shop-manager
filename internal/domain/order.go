package domain

import "time"

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending         OrderStatus = "pending"
	OrderStatusAwaitingPayment OrderStatus = "awaiting_payment"
	OrderStatusPaid            OrderStatus = "paid"
	OrderStatusProcessing      OrderStatus = "processing"
	OrderStatusCompleted       OrderStatus = "completed"
	OrderStatusCancelled       OrderStatus = "cancelled"
)

// Order represents a customer order
type Order struct {
	ID            string      // Unique order ID
	UserID        int         // VK user ID
	Item          *Item       // Ordered item
	Status        OrderStatus // Order status
	PrepaymentPaid bool       // Whether prepayment is completed
	TotalAmount   int         // Total amount (in kopeks/cents)
	Currency      string      // Currency symbol
	CreatedAt     time.Time   // Order creation time
	UpdatedAt     time.Time   // Last update time
}

// NewOrder creates a new order
func NewOrder(userID int, item *Item, amount int, currency string) *Order {
	now := time.Now()
	return &Order{
		ID:            generateOrderID(),
		UserID:        userID,
		Item:          item,
		Status:        OrderStatusPending,
		PrepaymentPaid: false,
		TotalAmount:   amount,
		Currency:      currency,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
}

// MarkPrepaymentPaid marks the order as prepayment paid
func (o *Order) MarkPrepaymentPaid() {
	o.PrepaymentPaid = true
	o.Status = OrderStatusPaid
	o.UpdatedAt = time.Now()
}

// UpdateStatus updates the order status
func (o *Order) UpdateStatus(status OrderStatus) {
	o.Status = status
	o.UpdatedAt = time.Now()
}

// generateOrderID generates a unique order ID (simple implementation)
func generateOrderID() string {
	return time.Now().Format("20060102150405")
}
