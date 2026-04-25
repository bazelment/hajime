package db

import (
	"context"
	"time"
)

const getGreeting = `-- name: GetGreeting :one
SELECT message FROM greetings WHERE name = $1 ORDER BY created_at DESC LIMIT 1
`

func (q *Queries) GetGreeting(ctx context.Context, name string) (string, error) {
	row := q.db.QueryRow(ctx, getGreeting, name)
	var message string
	err := row.Scan(&message)
	return message, err
}

const saveGreeting = `-- name: SaveGreeting :exec
INSERT INTO greetings (name, message) VALUES ($1, $2)
`

func (q *Queries) SaveGreeting(ctx context.Context, name, message string) error {
	_, err := q.db.Exec(ctx, saveGreeting, name, message)
	return err
}

const listGreetings = `-- name: ListGreetings :many
SELECT name, message, created_at FROM greetings ORDER BY created_at DESC LIMIT $1
`

type ListGreetingsRow struct {
	Name      string
	Message   string
	CreatedAt time.Time
}

func (q *Queries) ListGreetings(ctx context.Context, limit int32) ([]ListGreetingsRow, error) {
	rows, err := q.db.Query(ctx, listGreetings, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []ListGreetingsRow
	for rows.Next() {
		var i ListGreetingsRow
		if err := rows.Scan(&i.Name, &i.Message, &i.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}
