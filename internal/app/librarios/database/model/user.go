package model

import "time"

type User struct {
	ID          uint64  `gorm:"primary_key"`
	Name        string  `gorm:"size:30;uniqueIndex"`
	DisplayName *string `gorm:"size:30"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (User) TableName() string {
	return "users"
}
