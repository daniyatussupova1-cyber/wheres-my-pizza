package ports

import "context"

type Producer interface {
	PublishToNotification(ctx context.Context, body []byte) error
}
