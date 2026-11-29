package models

import (
	"github.com/google/uuid"
)

type TransactionCounter struct {
	ID                uuid.UUID `json:"-"`
	TransactionWindow string    `json:"-"`
	Hits              int64     `json:"-"`
	CreatedAt         NanoTime  `json:"-"`
	UpdatedAt         NanoTime  `json:"-"`
}
