package yes24

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"regexp"
	"strings"

	"github.com/librarios/librarios-go/internal/pkg/model"
	"github.com/librarios/librarios-go/internal/pkg/net"
)

type GoodsInfo struct {
	Context       string       `json:"@context"`
	Type          []string     `json:"@type"`
	Name          string       `json:"name"`
	Image         ImageObject  `json:"image"`
	Description   string       `json:"description"`
	Genre         []string     `json:"genre"`
	Keywords      string       `json:"keywords"`
	ISBN          string       `json:"isbn"`
	BookFormat    string       `json:"bookFormat"`
	DatePublished string       `json:"datePublished"`
	NumberOfPages int          `json:"numberOfPages"`
	InLanguage    string       `json:"inLanguage"`
	URL           string       `json:"url"`
	Author        NameWithType `json:"author"`
	Publisher     NameWithType `json:"publisher"`
	Offers        Offers       `json:"offers"`
}

type NameWithType struct {
	Type string `json:"@type"`
	Name string `json:"name"`
}

type ImageObject struct {
	Type            string       `json:"@type"`
	ContentURL      string       `json:"contentUrl"`
	Name            string       `json:"name"`
	Description     string       `json:"description"`
	CreditText      string       `json:"creditText"`
	Creator         NameWithType `json:"creator"`
	CopyrightNotice string       `json:"copyrightNotice"`
}

type Offers struct {
	Type          string `json:"@type"`
	Price         int    `json:"price"`
	PriceCurrency string `json:"priceCurrency"`
	Availability  string `json:"availability"`
	URL           string `json:"url"`
	ItemCondition string `json:"itemCondition"`
}

func getGoodsHtml(id string) (string, error) {
	url := fmt.Sprintf("https://www.yes24.com/Product/Goods/%s", id)
	return net.GetHtml(url)
}

func newBookInfoFromGoodsInfo(info GoodsInfo) *model.BookInfo {
	keywords := strings.Split(info.Keywords, ",")
	authors, translators, reviewers := parseAuthor(info.Author.Name)
	offers := info.Offers

	return &model.BookInfo{
		Title:         html.UnescapeString(info.Name),
		Description:   info.Description,
		Genre:         info.Genre,
		Keywords:      keywords,
		Authors:       authors,
		Translators:   translators,
		Reviewers:     reviewers,
		Publisher:     info.Publisher.Name,
		ISBN:          info.ISBN,
		PublishedDate: info.DatePublished,
		Pages:         info.NumberOfPages,
		Price:         fmt.Sprintf("%d", offers.Price),
		PriceCurrency: offers.PriceCurrency,
		URL:           info.URL,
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

func extractBookInfo(htmlText string) (*model.BookInfo, error) {
	re := regexp.MustCompile(`(?m)<script type="application/ld\+json">((\n|.)*?)</script>`)
	matches := re.FindStringSubmatch(htmlText)
	if len(matches) == 0 {
		return nil, errors.New("goods info not foundin html")
	}

	// parse goods info JSON
	infoJson := matches[1]
	var info GoodsInfo
	if err := json.Unmarshal([]byte(infoJson), &info); err != nil {
		// 타입 불일치(UnmarshalTypeError)는 해당 필드만 건너뛰고 나머지 필드는
		// 정상적으로 채워지므로, 파싱된 부분 데이터를 그대로 사용한다.
		// (스키마 변경 등으로 일부 필드 타입이 바뀌어도 정보 추출이 가능하도록)
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			logger.Warn("goods info partially parsed; skipping mismatched field",
				"field", typeErr.Field, "error", err.Error())
		} else {
			logger.Error("failed to unmarshal goods info JSON", "error", err.Error(), "json", infoJson)
			return nil, err
		}
	}

	bookInfo := newBookInfoFromGoodsInfo(info)

	// extract original title
	originalTitle := extractOriginalTitle(htmlText)
	if originalTitle != "" {
		bookInfo.OriginalTitle = html.UnescapeString(originalTitle)
	}

	return bookInfo, nil
}

func extractOriginalTitle(htmlText string) string {
	re := regexp.MustCompile(`원제 : <a.*>(.+)<\/a>`)
	matches := re.FindStringSubmatch(htmlText)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}
