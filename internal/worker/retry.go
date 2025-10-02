package worker

import (
	"math/rand/v2"
	"time"
)

type RetryPolicy struct {
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	JitterPct   float64
	Retryable   func(error) bool
}

func (p RetryPolicy) Backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}

	d := p.BaseDelay * (1 << (attempt - 1))
	if d > p.MaxDelay {
		d = p.MaxDelay
	}

	if p.JitterPct > 0 {
		j := 1 + ((rand.Float64()*2 - 1) * p.JitterPct)
		d = time.Duration(float64(d) * j)
	}

	return d
}
