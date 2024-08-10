package controller

import (
	"context"
	"errors"
	"github.com/google/go-cmp/cmp"
	"github.com/librarios/librarios-go/internal/app/librarios/dto"
	"github.com/librarios/librarios-go/internal/app/librarios/service"
	"github.com/librarios/librarios-go/internal/pkg/xtime"
	"github.com/samber/lo"
	"goyave.dev/goyave/v5/util/testutil"
	"net/http"
	"net/http/httptest"
	"testing"
)

type MockBookService struct {
	books []*dto.Book
}

var testBook1 = dto.Book{
	ID:            1,
	Title:         "Title",
	TitleLong:     "TitleLong",
	ISBN10:        "ISBN10",
	ISBN13:        "ISBN13",
	DeweyDecimal:  "DeweyDecimal",
	Publisher:     "Publisher",
	Language:      "Language",
	DatePublished: xtime.NewDate(2024, 10, 14),
	Edition:       "",
	Pages:         200,
	Dimensions:    &dto.Dimension{Width: "width", Height: "height", Depth: "depth"},
	Overview:      "overview",
	MSRP:          20000,
	Authors:       nil,
}

func newMockBookService() *MockBookService {
	return &MockBookService{
		books: []*dto.Book{&testBook1},
	}
}

func (s *MockBookService) GetByID(_ context.Context, id uint64) (*dto.Book, error) {
	book, _ := lo.Find(s.books, func(book *dto.Book) bool {
		return book.ID == id
	})
	return book, nil
}

func (s *MockBookService) Add(_ context.Context, addBook *dto.AddBook) (*dto.Book, error) {
	if _, exists := lo.Find(s.books, func(book *dto.Book) bool {
		return book.ISBN10 == addBook.ISBN10 || book.ISBN13 == addBook.ISBN13
	}); exists {
		return nil, errors.New("book already exists")
	}

	book := &dto.Book{
		Title:         addBook.Title,
		TitleLong:     addBook.TitleLong,
		ISBN10:        addBook.ISBN10,
		ISBN13:        addBook.ISBN13,
		DeweyDecimal:  addBook.DeweyDecimal,
		Publisher:     addBook.Publisher,
		Language:      addBook.Language,
		DatePublished: addBook.DatePublished,
		Edition:       addBook.Edition,
		Pages:         addBook.Pages,
		Dimensions:    addBook.Dimensions,
		Overview:      addBook.Overview,
		MSRP:          addBook.MSRP,
		Authors:       nil,
	}
	s.books[book.ID] = book
	return book, nil
}

func (s *MockBookService) GetByISBN10(_ context.Context, isbn10 string) (*dto.Book, error) {
	book, _ := lo.Find(s.books, func(book *dto.Book) bool {
		return book.ISBN10 == isbn10
	})
	return book, nil
}

func (s *MockBookService) GetByISBN13(_ context.Context, isbn13 string) (*dto.Book, error) {
	book, _ := lo.Find(s.books, func(book *dto.Book) bool {
		return book.ISBN13 == isbn13
	})
	return book, nil
}

func (*MockBookService) Name() string {
	return service.Book
}

func TestBookController_GetByID(t *testing.T) {
	server := setupTestServer(t)
	f := func(endpoint string, wantedBook *dto.Book, wantedCode int) {
		req := httptest.NewRequest(http.MethodGet, endpoint, nil)
		res := server.TestRequest(req)
		defer res.Body.Close()

		book, _ := testutil.ReadJSONBody[*dto.Book](res.Body)
		if diff := cmp.Diff(wantedBook, book); diff != "" {
			t.Errorf("GET %s : -want, +got:\n%s", endpoint, diff)
		}
		if diff := cmp.Diff(wantedCode, res.StatusCode); diff != "" {
			t.Errorf("GET %s : -want, +got:\n%s", endpoint, diff)
		}
	}

	f("/books/1", &testBook1, http.StatusOK)
	f("/books/2", nil, http.StatusNotFound)
}
