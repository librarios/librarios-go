package model

import (
	"time"
)

type BookGraph struct {
	FromBookID   uint64 `gorm:"primary_key"`
	ToBookID     uint64 `gorm:"primary_key"`
	RelationType uint8
	UserID       uint64
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (BookGraph) TableName() string {
	return "book_graphs"
}
