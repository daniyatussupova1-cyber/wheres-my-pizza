package ports

import "context"

type Producer interface {
	PublishToKitchen(ctx context.Context, order_type string, priority int, body []byte) error
}
