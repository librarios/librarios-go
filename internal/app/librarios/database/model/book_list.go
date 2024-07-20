package model

import "time"

type BookList struct {
	ID        uint64 `gorm:"primary_key"`
	Name      string `gorm:"size:100"`
	UserID    uint64 `gorm:"index"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Books     []Book `gorm:"many2many:book_list_books"`
}

func (BookList) TableName() string {
	return "book_lists"
}
