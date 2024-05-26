package yes24

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/librarios/cli/internal/pkg/net"
)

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

type GoodsInfo struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Genre       string        `json:"genre"`
	Keywords    string        `json:"keywords"`
	Author      NameWithType  `json:"author"`
	Publisher   NameWithType  `json:"publisher"`
	Url         string        `json:"url"`
	WorkExample []WorkExample `json:"workExample"`
}

type NameWithType struct {
	Type string `json:"@type"`
	Name string `json:"name"`
}

type WorkExample struct {
	Isbn            string          `json:"isbn"`
	DatePublished   string          `json:"datePublished"`
	PotentialAction PotentialAction `json:"potentialAction"`
}

type PotentialAction struct {
	ExpectsAcceptanceOf ExpectsAcceptanceOf `json:"expectsAcceptanceOf"`
}

type ExpectsAcceptanceOf struct {
	Type          string `json:"@type"`
	Price         string `json:"price"`
	PriceCurrency string `json:"priceCurrency"`
	Availability  string `json:"availability"`
}

func getGoodsHtml(id string) (string, error) {
	url := fmt.Sprintf("https://www.yes24.com/Product/Goods/%s", id)
	return net.GetHtml(url)
}

func newBookInfoFromGoodsInfo(info GoodsInfo) *BookInfo {
	keywords := strings.Split(info.Keywords, ",")
	authors, translators, reviewers := parseAuthor(info.Author.Name)
	work := info.WorkExample[0]

	return &BookInfo{
		Title:         html.UnescapeString(info.Name),
		Description:   info.Description,
		Genre:         info.Genre,
		Keywords:      keywords,
		Authors:       authors,
		Translators:   translators,
		Reviewers:     reviewers,
		Publisher:     info.Publisher.Name,
		Isbn:          work.Isbn,
		PublishedDate: work.DatePublished,
		Price:         work.PotentialAction.ExpectsAcceptanceOf.Price,
		PriceCurrency: work.PotentialAction.ExpectsAcceptanceOf.PriceCurrency,
		Url:           info.Url,
	}
}

func removeSuffix(s string, suffixes []string) (string, bool) {
	for _, suffix := range suffixes {
		if strings.HasSuffix(s, suffix) {
			return strings.CutSuffix(s, suffix)
		}
	}
	return s, false
}

func parseAuthor(str string) ([]string, []string, []string) {
	tokens := strings.Split(str, "/")

	var authors, translators, reviewers []string

	for i, token := range tokens {
		var before string
		found := false

		if before, found = removeSuffix(token, []string{" 저", " 공저"}); found {
			authors = strings.Split(before, ",")
		}

		if !found {
			if before, found = removeSuffix(token, []string{" 역", " 공역"}); found {
				translators = strings.Split(before, ",")
			}
		}

		if !found {
			if before, found = removeSuffix(token, []string{" 감수"}); found {
				reviewers = strings.Split(before, ",")
			}
		}

		if !found {
			switch i {
			case 0:
				authors = strings.Split(token, ",")
			case 1:
				translators = strings.Split(token, ",")
			case 2:
				reviewers = strings.Split(token, ",")
			}
		}
	}

	return authors, translators, reviewers
}

func extractBookInfo(htmlText string) (*BookInfo, error) {
	re := regexp.MustCompile(`(?m)<script type="application/ld\+json">((\n|.)*?)</script>`)
	matches := re.FindStringSubmatch(htmlText)
	if len(matches) == 0 {
		return nil, errors.New("goods info not foundin html")
	}

	// parse goods info JSON
	infoJson := matches[1]
	var info GoodsInfo
	if err := json.Unmarshal([]byte(infoJson), &info); err != nil {
		return nil, err
	}

	bookInfo := newBookInfoFromGoodsInfo(info)
	return bookInfo, nil
}
