package model

import (
	"gorm.io/datatypes"
)

type Dimension struct {
	Length float64
	Width  float64
	Height float64
	Weight float64
}

type Book struct {
	ID            uint64 `gorm:"primary_key"`
	Title         string `gorm:"size:100"`
	TitleLong     string `gorm:"size:255"`
	ISBN10        string `gorm:"size:10"`
	ISBN13        string `gorm:"size:13;uniqueIndex"`
	DeweyDecimal  string `gorm:"size:8"`
	Publisher     string `gorm:"size:40"`
	Language      string `gorm:"size:20"`
	DatePublished datatypes.Date
	Edition       *string `gorm:"size:20"`
	Pages         uint16
	Dimensions    *datatypes.JSONType[Dimension]
	Overview      *string
	MSRP          float64  `gorm:"type:numeric(10,2)"`
	Authors       []Author `gorm:"many2many:book_authors"`
}

func (Book) TableName() string {
	return "books"
}
