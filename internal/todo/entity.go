package todo

import "time"

type Todo struct {
	ID          uint
	Task        string
	Description string
	Done        bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
