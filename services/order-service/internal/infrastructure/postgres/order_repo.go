package postgres

import "order-service/internal/entity"

func (p *Postgres) CreateOrder(order entity.Order) {
	// const op = "infrastructure.postgres.CreateOrder"

	// stmt := `
	// INSERT INTO orders (number, customer_name, type,)
	// VALUES ('Joe', 'Cool')
	// RETURNING id;
	// `
}

func (p *Postgres) GetOrders() {
}

func (p *Postgres) GetOrderById() {
}

func (p *Postgres) UpdateOrder() {
}

func (p *Postgres) DeleteOrder() {
}
