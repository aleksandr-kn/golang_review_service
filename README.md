# Review Service

Pet-project on Go: async hotel review processing microservice.

HTTP API -> Redis queue -> Worker Pool -> SQLite.

## Stack

- Go, chi (router)
- Redis (message queue via LPUSH/BRPOP)
- SQLite (storage, pure Go driver)
- Docker Compose

## Architecture

```
POST /reviews -> Handler -> Service -> SQLite (status: pending)
                                    -> Redis queue
                                              |
                              Worker Pool (N goroutines)
                                              |
                              Service.ProcessReview -> SQLite (status: approved/rejected)
```

Reviews are validated asynchronously by workers: text length, rating range (1-5), stop-words filter.

## Requirements

- Docker & Docker Compose

## Quick start

```bash
docker compose up --build
```

## API

### Create review

```
POST /reviews
Content-Type: application/json

{
  "hotel_id": "hotel_1",
  "author": "John",
  "rating": 5,
  "text": "Great hotel, highly recommend!"
}
```

Response `201`:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "hotel_id": "hotel_1",
  "author": "John",
  "rating": 5,
  "text": "Great hotel, highly recommend!",
  "status": "pending",
  "created_at": "2025-01-01T12:00:00Z"
}
```

### Get review by ID

```
GET /reviews/{id}
```

### List reviews by hotel

```
GET /reviews?hotel_id=hotel_1
```

## Configuration (env)

| Variable | Default | Description |
|---|---|---|
| `PORT` | 8080 | HTTP server port |
| `REDIS_ADDR` | localhost:6379 | Redis address |
| `WORKERS_COUNT` | 3 | Number of worker goroutines |
| `DB_PATH` | ./reviews.db | SQLite database path |

## Validation rules

- Text shorter than 10 characters -> rejected
- Rating outside 1-5 -> rejected
- Contains stop-words (spam, casino, etc.) -> rejected
- Otherwise -> approved
