package controller

import (
	"context"
	"errors"
	"github.com/librarios/librarios-go/internal/app/librarios/dto"
	"github.com/librarios/librarios-go/internal/app/librarios/service"
	"github.com/librarios/librarios-go/internal/pkg/xtime"
	"goyave.dev/goyave/v5"
	_ "goyave.dev/goyave/v5/database/dialect/sqlite"
	"goyave.dev/goyave/v5/util/testutil"
	"net/http"
	"net/http/httptest"
	"testing"
)

type MockService struct{}

func (*MockService) GetByID(_ context.Context, id uint64) (*dto.Book, error) {
	edition := "1"
	overview := "overview"
	return &dto.Book{
		ID:            id,
		Title:         "Title",
		TitleLong:     "TitleLong",
		ISBN10:        "ISBN10",
		ISBN13:        "ISBN13",
		DeweyDecimal:  "DeweyDecimal",
		Publisher:     "Publisher",
		Language:      "Language",
		DatePublished: xtime.NewDate(2024, 10, 14),
		Edition:       &edition,
		Pages:         200,
		Dimensions:    &dto.Dimension{Width: "width", Height: "height", Depth: "depth"},
		Overview:      &overview,
		MSRP:          20000,
		Authors:       nil,
	}, nil
}

func (*MockService) Add(_ context.Context, addBook *dto.AddBook) (*dto.Book, error) {
	return nil, errors.New("not implemented")
}

func (*MockService) GetByISBN10(ctx context.Context, isbn10 string) (*dto.Book, error) {
	return nil, errors.New("not implemented")
}

func (*MockService) GetByISBN13(ctx context.Context, isbn13 string) (*dto.Book, error) {
	return nil, errors.New("not implemented")
}

func (*MockService) Name() string {
	return service.Book
}

func TestGetByID(t *testing.T) {
	server := testutil.NewTestServer(t, "config.test.json")

	server.RegisterService(&MockService{})
	server.RegisterRoutes(func(_ *goyave.Server, r *goyave.Router) {
		r.Controller(&BookController{})
	})

	request := httptest.NewRequest(http.MethodGet, "/books/1", nil)
	response := server.TestRequest(request)
	defer func() {
		_ = response.Body.Close()
	}()
}
