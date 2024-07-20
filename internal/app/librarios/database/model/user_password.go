package model

import "time"

type UserPassword struct {
	ID             uint64 `gorm:"primary_key"`
	UserID         uint64 `gorm:"uniqueIndex"`
	HashedPassword string `gorm:"size:64"`
	SaltHash       string `gorm:"size:64"`
	HashAlgorithm  string `gorm:"size:10"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (UserPassword) TableName() string {
	return "user_passwords"
}
