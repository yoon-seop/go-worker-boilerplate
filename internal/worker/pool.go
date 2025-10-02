package worker

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/yoon-seop/go-worker-boilerplate/internal/queue"
)

type Pool struct {
	q      queue.Receiver
	h      Handler
	rp     RetryPolicy
	size   int
	logger *slog.Logger
}

func NewPool(q queue.Receiver, h Handler, rp RetryPolicy, size int, logger *slog.Logger) *Pool {
	return &Pool{q: q, h: h, rp: rp, size: size, logger: logger}
}

func (p *Pool) Run(ctx context.Context) error {
	errCh := make(chan error, p.size)

	for i := 0; i < p.size; i++ {
		go func() {
			for {
				select {
				case <-ctx.Done():
					errCh <- ctx.Err()
					return
				default:
				}

				job, err := p.q.Receive(ctx)
				if err != nil {
					if errors.Is(err, context.Canceled) {
						errCh <- err
						return
					}

					time.Sleep(200 * time.Millisecond)
					continue
				}

				attempt := job.Attempts
				for {
					if err := p.h.Handle(ctx, job.Type, job.Payload); err != nil {
						attempt++
						retryable := true
						if p.rp.Retryable != nil {
							retryable = p.rp.Retryable(err)
						}
						if attempt >= p.rp.MaxAttempts || !retryable {
							_ = p.q.Nack(ctx, job, false) // DLQ로 보내는 건 브로커별 구현
							p.logger.Error("job failed (final)", "id", job.ID, "err", err)
							break
						}
						backoff := p.rp.Backoff(attempt)
						p.logger.Warn("job retry", "id", job.ID, "attempt", attempt, "backoff", backoff, "err", err)
						time.Sleep(backoff)
						continue
					}
					_ = p.q.Ack(ctx, job)
					break
				}
			}
		}()
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}
