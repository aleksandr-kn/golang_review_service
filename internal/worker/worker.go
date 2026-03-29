package worker

import (
	"context"
	"log"
	"strings"

	"review-service/internal/broker"
	"review-service/internal/service"
)

type Pool struct {
	broker  broker.ReviewBroker
	service *service.ReviewService
	count   int
}

func NewPool(brk broker.ReviewBroker, svc *service.ReviewService, count int) *Pool {
	return &Pool{broker: brk, service: svc, count: count}
}

// Start запускает count горутин, каждая в цикле: Consume -> ProcessReview.
func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.count; i++ {
		go func(workerID int) {
			log.Printf("[worker %d] запущен", workerID)

			for {
				select {
				case <-ctx.Done():
					log.Printf("[worker %d] остановлен", workerID)
					return
				default:
				}

				review, err := p.broker.Consume(ctx)
				if err != nil {
					if ctx.Err() != nil {
						log.Printf("[worker %d] остановлен (контекст отменен)", workerID)
						return
					}
					// BRPOP timeout - очередь пуста, пробуем снова
					if strings.Contains(err.Error(), "redis: nil") {
						continue
					}
					log.Printf("[worker %d] ошибка при чтении из очереди: %v", workerID, err)
					continue
				}

				if err := p.service.ProcessReview(ctx, review); err != nil {
					log.Printf("[worker %d] ошибка при обработке отзыва %s: %v", workerID, review.ID, err)
				}
			}
		}(i)
	}
}
