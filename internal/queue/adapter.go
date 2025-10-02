package queue

import (
	"context"
	"encoding/json"
)

type Job struct {
	ID       string
	Type     string
	Payload  json.RawMessage `json:"payload"`
	Attempts int
}

type Receiver interface {
	Receive(ctx context.Context) (Job, error)
	Ack(ctx context.Context, job Job) error
	Nack(ctx context.Context, job Job, requeue bool) error
	Close(ctx context.Context) error
}
