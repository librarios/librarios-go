package yes24

import (
	"fmt"
	"os"
	"strings"

	"github.com/librarios/librarios-go/internal/pkg/model"
)

func GetBookInfo(id string) (*model.BookInfo, error) {
	html, err := getGoodsHtml(id)
	if err != nil {
		return nil, err
	}

	book, err := extractBookInfo(html)
	if err != nil {
		return nil, err
	}

	return book, nil
}

func WriteBookInfo(info *model.BookInfo, filename string) error {
	lines := []string{
		fmt.Sprintf("isbn=%s", info.Isbn),
		"origPubDate=",
		"origTitle=",
		fmt.Sprintf("pubDate=%s", info.PublishedDate),
		"scanDate=",
		"scanPages=",
		fmt.Sprintf("price=%s", info.Price),
	}
	return os.WriteFile(filename, []byte(strings.Join(lines, "\n")), 0777)
}
