package controller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/librarios/librarios-go/internal/app/librarios/dto"
	"github.com/librarios/librarios-go/internal/app/librarios/service"
	"github.com/samber/lo"
	"gorm.io/gorm"
	"goyave.dev/goyave/v5/util/testutil"
)

type MockBookService struct {
	books []*dto.Book
	maxID uint64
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
	DatePublished: "2024-10-14",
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
		maxID: testBook1.ID,
	}
}

func (s *MockBookService) GetByID(_ context.Context, id uint64) (*dto.Book, error) {
	book, _ := lo.Find(s.books, func(book *dto.Book) bool {
		return book.ID == id
	})
	return book, nil
}

func (s *MockBookService) Create(_ context.Context, addBook *dto.AddBook) (*dto.Book, error) {
	if addBook == nil {
		return nil, errors.New("cannot add nil")
	}
	if _, exists := lo.Find(s.books, func(book *dto.Book) bool {
		return book.ISBN10 == addBook.ISBN10 || book.ISBN13 == addBook.ISBN13
	}); exists {
		return nil, gorm.ErrDuplicatedKey
	}

	s.maxID = s.maxID + 1
	book := &dto.Book{
		ID:            s.maxID,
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
	s.books = append(s.books, book)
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

func TestBookController_Show(t *testing.T) {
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

func TestBookController_Create(t *testing.T) {
	server := setupTestServer(t)
	f := func(title string, addBook *dto.AddBook, wantedBook *dto.Book, wantedCode int) {
		req := httptest.NewRequest(http.MethodPost, "/books", testutil.ToJSON(addBook))
		req.Header.Set("Content-Type", "application/json")
		res := server.TestRequest(req)
		defer res.Body.Close()

		if diff := cmp.Diff(wantedCode, res.StatusCode); diff != "" {
			t.Errorf("%s: POST /books : -want, +got:\n%s", title, diff)
			return
		}
		if wantedCode >= 400 {
			return
		}
		book, _ := testutil.ReadJSONBody[*dto.Book](res.Body)
		if diff := cmp.Diff(wantedBook, book, cmpopts.IgnoreFields(dto.Book{}, "ID")); diff != "" {
			t.Errorf("%s: POST /books : -want, +got:\n%s", title, diff)
		}
	}

	newBook := &dto.AddBook{
		Title:         "New Title",
		TitleLong:     "New Title Long",
		ISBN10:        "0987654321",
		ISBN13:        "0987654321DEF",
		DeweyDecimal:  "000",
		Publisher:     "New Publisher",
		Language:      "New Language",
		DatePublished: "2025-12-31",
		Edition:       "1st",
		Pages:         300,
		Dimensions:    &dto.Dimension{Width: "10cm", Height: "20cm", Depth: "5cm"},
		Overview:      "New book overview",
		MSRP:          30000,
	}

	wantedBook := &dto.Book{
		Title:         newBook.Title,
		TitleLong:     newBook.TitleLong,
		ISBN10:        newBook.ISBN10,
		ISBN13:        newBook.ISBN13,
		DeweyDecimal:  newBook.DeweyDecimal,
		Publisher:     newBook.Publisher,
		Language:      newBook.Language,
		DatePublished: newBook.DatePublished,
		Edition:       newBook.Edition,
		Pages:         newBook.Pages,
		Dimensions:    newBook.Dimensions,
		Overview:      newBook.Overview,
		MSRP:          newBook.MSRP,
	}

	f("created", newBook, wantedBook, http.StatusCreated)
	f("conflict", newBook, nil, http.StatusConflict)
}
