package entity

import "time"

type OuboxEvent struct {
	ID         int64
	EventType  string
	RoutingKey string
	Payload    []byte
	Status     string
	Attempts   int
	NextRetry  time.Time
}
