package main

import (
	"context"
	"log"

	"github.com/yoon-seop/go-worker-boilerplate/internal/app"
)

func main() {
	ctx, cancel := app.WithShutdown(context.Background())
	defer cancel()

	if err := app.Run(ctx); err != nil && err != context.Canceled {
		log.Fatalf("exit with error: %v", err)
	}
}
