package entity

import "time"

type Order struct {
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Number          string
	CustomerName    string
	OrderType       string
	TableNumber     int
	DeliveryAddress string
	TotalAmount     float64
	Priority        int
	Status          string
	ProcessedBy     string
	CompletedAt     time.Time
}

type OrderItems struct {
	CreatedAt time.Time
	OrderId   int
	Name      string
	Quantity  int
	Price     float64
}
