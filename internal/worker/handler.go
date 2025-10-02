package worker

import (
	"context"
	"fmt"
)

type Handler interface {
	Handle(ctx context.Context, jobType string, payload []byte) error
}

type DemoHandler struct{}

func (h *DemoHandler) Handle(ctx context.Context, jobType string, payload []byte) error {
	switch jobType {
	case "email.send":
		fmt.Printf("hello world\n")
		return nil
	default:
		return fmt.Errorf("unknown job type: %s", jobType)
	}
}
