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

func CreateFilename(bookInfo *model.BookInfo, includeAuthor bool) string {
	if includeAuthor {
		author := strings.Join(bookInfo.Authors, ",")
		return NormalizeFilename(
			fmt.Sprintf("%s - %s (%s)", author, bookInfo.Title, bookInfo.GetPublishedYear()),
		)
	} else {
		return NormalizeFilename(
			fmt.Sprintf("%s (%s)", bookInfo.Title, bookInfo.GetPublishedYear()),
		)
	}
}

func WriteBookInfo(info *model.BookInfo, filename string) error {
	lines := []string{
		fmt.Sprintf("isbn=%s", info.ISBN),
		"origPubDate=",
		fmt.Sprintf("origTitle=%s", info.OriginalTitle),
		fmt.Sprintf("pubDate=%s", info.PublishedDate),
		"scanDate=",
		"scanPages=",
		fmt.Sprintf("price=%s", info.Price),
	}
	return os.WriteFile(filename, []byte(strings.Join(lines, "\n")), 0o777)
}
