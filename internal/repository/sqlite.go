package repository

import (
	"context"
	"database/sql"
	"fmt"

	"review-service/internal/model"

	_ "modernc.org/sqlite"
)

type SQLiteRepository struct {
	db *sql.DB
}

func NewSQLiteRepository(dbPath string) (*SQLiteRepository, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть БД: %w", err)
	}

	// WAL позволяет одновременное чтение и запись
	if _, err := db.ExecContext(context.Background(), "PRAGMA journal_mode=WAL"); err != nil {
		return nil, fmt.Errorf("не удалось включить WAL: %w", err)
	}

	createTable := `
		CREATE TABLE IF NOT EXISTS reviews (
			id         TEXT PRIMARY KEY,
			hotel_id   TEXT NOT NULL,
			author     TEXT NOT NULL,
			rating     INTEGER NOT NULL,
			text       TEXT NOT NULL,
			status     TEXT NOT NULL,
			created_at DATETIME NOT NULL
		)
	`
	if _, err := db.ExecContext(context.Background(), createTable); err != nil {
		return nil, fmt.Errorf("не удалось создать таблицу: %w", err)
	}

	return &SQLiteRepository{db: db}, nil
}

func (r *SQLiteRepository) Create(ctx context.Context, review model.Review) error {
	query := `
		INSERT INTO reviews (id, hotel_id, author, rating, text, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		review.ID, review.HotelID, review.Author,
		review.Rating, review.Text, review.Status, review.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("не удалось создать отзыв: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) UpdateStatus(ctx context.Context, id string, status string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE reviews SET status = ? WHERE id = ?`, status, id)
	if err != nil {
		return fmt.Errorf("не удалось обновить статус: %w", err)
	}
	return nil
}

func (r *SQLiteRepository) GetByID(ctx context.Context, id string) (*model.Review, error) {
	query := `SELECT id, hotel_id, author, rating, text, status, created_at FROM reviews WHERE id = ?`

	var review model.Review
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&review.ID, &review.HotelID, &review.Author,
		&review.Rating, &review.Text, &review.Status, &review.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось получить отзыв: %w", err)
	}
	return &review, nil
}

func (r *SQLiteRepository) ListByHotelID(ctx context.Context, hotelID string) ([]model.Review, error) {
	query := `SELECT id, hotel_id, author, rating, text, status, created_at FROM reviews WHERE hotel_id = ?`

	rows, err := r.db.QueryContext(ctx, query, hotelID)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список отзывов: %w", err)
	}
	defer rows.Close()

	reviews := make([]model.Review, 0)
	for rows.Next() {
		var review model.Review
		if err := rows.Scan(
			&review.ID, &review.HotelID, &review.Author,
			&review.Rating, &review.Text, &review.Status, &review.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("не удалось прочитать строку: %w", err)
		}
		reviews = append(reviews, review)
	}
	return reviews, nil
}

func (r *SQLiteRepository) Close() error {
	return r.db.Close()
}
