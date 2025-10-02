package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	client  *redis.Client
	key     string
	timeout time.Duration
}

func NewRedisQueue(addr, password, key string, db int, timeoutSec int) *RedisQueue {
	rq := &RedisQueue{
		client: redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: password,
			DB:       db,
		}),
		key:     key,
		timeout: time.Duration(timeoutSec) * time.Second,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rq.client.Ping(ctx).Err(); err != nil {
		fmt.Printf("addr: %s", addr)
		panic(fmt.Errorf("redis ping failed: %w", err))
	}
	return rq
}

func (r *RedisQueue) Enqueue(ctx context.Context, j Job) error {
	data, err := json.Marshal(j)
	if err != nil {
		return err
	}
	return r.client.LPush(ctx, r.key, data).Err()
}

func (r *RedisQueue) Receive(ctx context.Context) (Job, error) {
	res, err := r.client.BRPop(ctx, r.timeout, r.key).Result()
	if err != nil {
		return Job{}, err
	}
	if len(res) < 2 {
		return Job{}, fmt.Errorf("invalid redis response")
	}
	var j Job
	if err := json.Unmarshal([]byte(res[1]), &j); err != nil {
		return Job{}, err
	}
	j.Attempts++
	return j, nil
}

func (r *RedisQueue) Ack(_ context.Context, _ Job) error {
	return nil
}

func (r *RedisQueue) Nack(ctx context.Context, j Job, requeue bool) error {
	if requeue {
		return r.Enqueue(ctx, j)
	}

	return nil
}

func (r *RedisQueue) Close(_ context.Context) error {
	return r.client.Close()
}
