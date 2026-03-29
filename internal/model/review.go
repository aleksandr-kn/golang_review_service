package model

import "time"

const (
	StatusPending  = "pending"
	StatusApproved = "approved"
	StatusRejected = "rejected"
)

type Review struct {
	ID        string    `json:"id"`
	HotelID   string    `json:"hotel_id"`
	Author    string    `json:"author"`
	Rating    int       `json:"rating"`
	Text      string    `json:"text"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateReviewRequest - DTO для входящего запроса (без id, status, created_at).
type CreateReviewRequest struct {
	HotelID string `json:"hotel_id"`
	Author  string `json:"author"`
	Rating  int    `json:"rating"`
	Text    string `json:"text"`
}
