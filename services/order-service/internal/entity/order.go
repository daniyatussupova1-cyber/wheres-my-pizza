package entity

import "time"

type Order struct {
	ID           int64
	Number       string
	CustomerName string

	Type   OrderType
	Status OrderStatus

	TableNumber     *int
	DeliveryAddress *string

	TotalAmount int64
	Priority    int

	Items []Item

	CreatedAt time.Time
}

func NewOrder(customerName string,
	orderType OrderType,
	deliveryAddress string,
	tableNumber int,
	items []Item,
) Order {
	return Order{
		CustomerName: customerName,

		Type:   orderType,
		Status: OrderStatusReceived,

		TableNumber:     &tableNumber,
		DeliveryAddress: &deliveryAddress,

		Items: items,

		CreatedAt: time.Now(),
	}
}

type Item struct {
	Name     string
	Quantity int
	Price    int64
}

type OrderType string

const (
	OrderTypeTakeout  OrderType = "takeout"
	OrderTypeDelivery OrderType = "delivery"
	OrderTypeDine_in  OrderType = "dine_in"
)

type OrderStatus string

const (
	OrderStatusReceived  = "received"
	OrderStatusCooking   = "cooking"
	OrderStatusReady     = "ready"
	OrderStatusCompleted = "completed"
	OrderStatusCancelled = "cancelled"
)
