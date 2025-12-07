package model

type BookInfo struct {
	Title         string
	OriginalTitle string
	Description   string
	Genre         []string
	Keywords      []string
	Authors       []string
	Translators   []string
	Reviewers     []string
	Publisher     string
	ISBN          string
	PublishedDate string
	Pages         int
	Price         string
	PriceCurrency string
	URL           string
}

func (b *BookInfo) GetPublishedYear() string {
	return b.PublishedDate[:4]
}
