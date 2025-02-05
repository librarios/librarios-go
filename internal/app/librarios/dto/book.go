package dto

type Author struct {
	ID   uint64
	Name string
}

type Book struct {
	ID            uint64     `json:"ID,omitempty"`
	Title         string     `json:"title,omitempty"`
	TitleLong     string     `json:"titleLong,omitempty"`
	ISBN10        string     `json:"ISBN10,omitempty"`
	ISBN13        string     `json:"ISBN13,omitempty"`
	DeweyDecimal  string     `json:"deweyDecimal,omitempty"`
	Publisher     string     `json:"publisher,omitempty"`
	Language      string     `json:"language,omitempty"`
	DatePublished string     `json:"datePublished"`
	Edition       string     `json:"edition,omitempty"`
	Pages         uint16     `json:"pages,omitempty"`
	Dimensions    *Dimension `json:"dimensions,omitempty"`
	Overview      string     `json:"overview,omitempty"`
	MSRP          float64    `json:"MSRP,omitempty"`
	Authors       []Author   `json:"authors,omitempty"`
}

type Dimension struct {
	Width  string
	Height string
	Depth  string
}

type AddBook struct {
	Title         string     `json:"title,omitempty"`
	TitleLong     string     `json:"titleLong,omitempty"`
	ISBN10        string     `json:"ISBN10,omitempty"`
	ISBN13        string     `json:"ISBN13,omitempty"`
	DeweyDecimal  string     `json:"deweyDecimal,omitempty"`
	Publisher     string     `json:"publisher,omitempty"`
	Language      string     `json:"language,omitempty"`
	DatePublished string     `json:"datePublished"`
	Edition       string     `json:"edition,omitempty"`
	Pages         uint16     `json:"pages,omitempty"`
	Dimensions    *Dimension `json:"dimensions,omitempty"`
	Overview      string     `json:"overview,omitempty"`
	MSRP          float64    `json:"MSRP,omitempty"`
}

type UpdateBook struct{}

type UpsertResponse struct {
	Added   int        `json:"added"`
	Updated int        `json:"updated"`
	Failed  []*AddBook `json:"failed"`
}
