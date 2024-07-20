package dto

import (
	"gorm.io/datatypes"
	"time"
)

type Author struct {
	ID   uint64
	Name string
}

type Book struct {
	ID            uint64
	Title         string
	TitleLong     string
	ISBN10        string
	ISBN13        string
	DeweyDecimal  string
	Publisher     string
	Language      string
	DatePublished time.Time
	Edition       *string
	Pages         uint16
	Dimensions    *Dimension
	Overview      *string
	MSRP          float64
	Authors       []Author
}

type Dimension struct {
	Width  string
	Height string
	Depth  string
}

type AddBook struct {
	Title         string
	TitleLong     string
	ISBN10        string
	ISBN13        string
	DeweyDecimal  string
	Publisher     string
	Language      string
	DatePublished datatypes.Date
	Edition       *string
	Pages         uint16
	Dimensions    *Dimension
	Overview      *string
	MSRP          float64
}

type UpdateBook struct {
}
