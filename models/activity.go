package models

import (
	"time"

	"go.laravel.com/db"
)

type Activity struct {
	ID          int64                   `json:"id"`
	Description string                  `json:"description"`
	SubjectType *string                 `json:"subject_type"`
	SubjectID   *string                 `json:"subject_id"`
	Event       *string                 `json:"event"`
	CauserType  *string                 `json:"causer_type"`
	CauserID    *int64                  `json:"causer_id"`
	Properties  db.JSON[map[string]any] `json:"properties"`
	CreatedAt   time.Time               `json:"created_at"`
	UpdatedAt   time.Time               `json:"updated_at"`

	Causer *User `json:"causer,omitzero" model:"belongs_to,foreign_key=causer_id"`
}

func (Activity) TableName() string {
	return "activity_log"
}
