package db

import "time"

type Greeting struct {
	ID        int64
	Name      string
	Message   string
	CreatedAt time.Time
}
