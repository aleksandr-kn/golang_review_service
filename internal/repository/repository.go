package repository

import (
	"context"

	"review-service/internal/model"
)

type ReviewRepository interface {
	Create(ctx context.Context, review model.Review) error
	UpdateStatus(ctx context.Context, id string, status string) error
	GetByID(ctx context.Context, id string) (*model.Review, error)
	ListByHotelID(ctx context.Context, hotelID string) ([]model.Review, error)
}
