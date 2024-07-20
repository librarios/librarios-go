package model

import "gorm.io/datatypes"

type Author struct {
	ID             uint64 `gorm:"primary_key"`
	Name           string `gorm:"size:100"`
	I18nName       *datatypes.JSON
	AuthorImageUrl *string
}

func (Author) TableName() string {
	return "authors"
}
