package service

import (
	"context"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"review-service/internal/broker"
	"review-service/internal/model"
	"review-service/internal/repository"

	"github.com/google/uuid"
)

// В проде стоп-слова хранятся в БД или конфиг-сервисе
// и подгружаются при старте / обновляются периодически.
// В данном проекте сделал константу для упрощения.
var stopWords = []string{
	"спам", "реклама", "казино", "розыгрыш",
	"spam", "casino", "lottery", "бесплатно",
}

type ReviewService struct {
	repo   repository.ReviewRepository
	broker broker.ReviewBroker
}

func NewReviewService(repo repository.ReviewRepository, brk broker.ReviewBroker) *ReviewService {
	return &ReviewService{repo: repo, broker: brk}
}

// CreateReview сохраняет отзыв в БД со статусом pending и отправляет в очередь на обработку.
func (s *ReviewService) CreateReview(ctx context.Context, req model.CreateReviewRequest) (model.Review, error) {
	review := model.Review{
		ID:        uuid.New().String(),
		HotelID:   req.HotelID,
		Author:    req.Author,
		Rating:    req.Rating,
		Text:      req.Text,
		Status:    model.StatusPending,
		CreatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, review); err != nil {
		return model.Review{}, err
	}

	if err := s.broker.Publish(ctx, review); err != nil {
		log.Printf("[service] ошибка при публикации в очередь: %v", err)
		return review, nil
	}

	return review, nil
}

// ProcessReview валидирует отзыв и обновляет статус в БД. Вызывается воркером.
func (s *ReviewService) ProcessReview(ctx context.Context, review *model.Review) error {
	status := validate(review)
	log.Printf("[service] отзыв %s: %s -> %s", review.ID, review.Status, status)
	return s.repo.UpdateStatus(ctx, review.ID, status)
}

func (s *ReviewService) GetReview(ctx context.Context, id string) (*model.Review, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ReviewService) ListReviews(ctx context.Context, hotelID string) ([]model.Review, error) {
	return s.repo.ListByHotelID(ctx, hotelID)
}

// validate проверяет: длина текста >= 10 символов, рейтинг 1-5, отсутствие стоп-слов.
func validate(review *model.Review) string {
	if utf8.RuneCountInString(review.Text) < 10 {
		return model.StatusRejected
	}
	if review.Rating < 1 || review.Rating > 5 {
		return model.StatusRejected
	}

	loweredText := strings.ToLower(review.Text)
	for _, word := range stopWords {
		if strings.Contains(loweredText, word) {
			return model.StatusRejected
		}
	}

	return model.StatusApproved
}
