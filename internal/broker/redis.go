package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"review-service/internal/model"

	"github.com/redis/go-redis/v9"
)

const queueKey = "reviews:queue"

type RedisBroker struct {
	client *redis.Client
}

func NewRedisBroker(addr string) *RedisBroker {
	client := redis.NewClient(&redis.Options{Addr: addr})
	return &RedisBroker{client: client}
}

// Publish сериализует отзыв в JSON и кладет в очередь через LPUSH.
func (b *RedisBroker) Publish(ctx context.Context, review model.Review) error {
	data, err := json.Marshal(review)
	if err != nil {
		return fmt.Errorf("не удалось сериализовать отзыв: %w", err)
	}

	if err := b.client.LPush(ctx, queueKey, data).Err(); err != nil {
		return fmt.Errorf("не удалось опубликовать отзыв в очередь: %w", err)
	}
	return nil
}

// Consume блокирующе извлекает отзыв из очереди (BRPOP, FIFO).
// Таймаут 5с - чтобы периодически проверять отмену контекста.
func (b *RedisBroker) Consume(ctx context.Context) (*model.Review, error) {
	result, err := b.client.BRPop(ctx, 5*time.Second, queueKey).Result()
	if err != nil {
		return nil, fmt.Errorf("ошибка при чтении из очереди: %w", err)
	}

	var review model.Review
	if err := json.Unmarshal([]byte(result[1]), &review); err != nil {
		return nil, fmt.Errorf("не удалось десериализовать отзыв: %w", err)
	}
	return &review, nil
}

func (b *RedisBroker) Close() error {
	return b.client.Close()
}
