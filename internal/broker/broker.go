package broker

import (
	"context"

	"review-service/internal/model"
)

type ReviewBroker interface {
	Publish(ctx context.Context, review model.Review) error
	// Consume блокируется до появления нового сообщения в очереди.
	Consume(ctx context.Context) (*model.Review, error)
}
