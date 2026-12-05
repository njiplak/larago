package models

import "time"

type Setting struct {
	ID        int64      `json:"id"`
	Key       string     `json:"key"`
	Value     *string    `json:"value"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}
