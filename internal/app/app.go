package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/yoon-seop/go-worker-boilerplate/internal/config"
	"github.com/yoon-seop/go-worker-boilerplate/internal/observability"
	"github.com/yoon-seop/go-worker-boilerplate/internal/queue"
	"github.com/yoon-seop/go-worker-boilerplate/internal/worker"
)

func Run(ctx context.Context) error {
	conf, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	httpSrv := observability.Serve(conf.Server.HTTPAddr)
	defer httpSrv.Close()

	var rcv queue.Receiver
	switch conf.Queue.Driver {
	case "redis":
		rcv = queue.NewRedisQueue(
			conf.Queue.Redis.Addr,
			conf.Queue.Redis.Password,
			conf.Queue.Redis.ListKey,
			conf.Queue.Redis.DB,
			conf.Queue.Redis.BRPopTimeoutSec,
		)
	case "memory", "":
		rcv = queue.NewMemoryQueue()
	default:
		return fmt.Errorf("unknown queue driver: %s", conf.Queue.Driver)
	}
	defer rcv.Close(ctx)

	h := &worker.DemoHandler{}
	rp := worker.RetryPolicy{
		MaxAttempts: 5,
		BaseDelay:   200 * time.Millisecond,
		MaxDelay:    5 * time.Second,
		JitterPct:   0.2,
		Retryable:   func(error) bool { return true },
	}
	logger := slog.Default()

	pool := worker.NewPool(rcv, h, rp, conf.Worker.Size, logger)

	return pool.Run(ctx)
}
