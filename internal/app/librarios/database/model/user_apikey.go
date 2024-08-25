package model

import (
	"time"

	"gorm.io/datatypes"
)

type UserApiKey struct {
	ID          uint64  `gorm:"primary_key"`
	UserID      uint64  `gorm:"index"`
	ApikeyHash  string  `gorm:"size:64;uniqueIndex"`
	Description *string `gorm:"size:40"`
	Scopes      *datatypes.JSON
	CreatedAt   time.Time
	ExpireAfter *time.Time
}

func (UserApiKey) TableName() string {
	return "user_apikeys"
}
