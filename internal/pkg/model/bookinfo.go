package model

type BookInfo struct {
	Title         string
	Description   string
	Genre         string
	Keywords      []string
	Authors       []string
	Translators   []string
	Reviewers     []string
	Publisher     string
	Isbn          string
	PublishedDate string
	Price         string
	PriceCurrency string
	Url           string
}

func (b *BookInfo) GetPublishedYear() string {
	return b.PublishedDate[:4]
}
