-- name: GetGreeting :one
SELECT message FROM greetings WHERE name = $1 ORDER BY created_at DESC LIMIT 1;

-- name: SaveGreeting :exec
INSERT INTO greetings (name, message) VALUES ($1, $2);

-- name: ListGreetings :many
SELECT name, message, created_at FROM greetings ORDER BY created_at DESC LIMIT $1;
