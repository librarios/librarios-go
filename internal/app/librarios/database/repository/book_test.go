package repository

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/librarios/librarios-go/internal/app/librarios/database/model"
	"github.com/librarios/librarios-go/internal/pkg/timex"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func newBook1() *model.Book {
	return &model.Book{
		Title:         "Title",
		TitleLong:     "TitleLong",
		ISBN10:        "1234567890",
		ISBN13:        "1234567890123",
		DeweyDecimal:  "",
		Publisher:     "",
		Language:      "ko-KR",
		DatePublished: datatypes.Date(timex.NewDate(2015, 10, 15)),
		Edition:       nil,
		Pages:         100,
		Dimensions:    nil,
		Overview:      nil,
		MSRP:          10000,
		Authors:       nil,
	}
}

func TestCreate(t *testing.T) {
	// given
	db := setupTestServer(t).DB()
	_ = db.AutoMigrate(&model.Book{})
	repo := NewBook(db)

	// when
	created, err := repo.Create(context.Background(), newBook1())
	if err != nil {
		t.Fatalf("failed to create book: %v", err)
	}
	got, _ := repo.GetByID(context.Background(), created.ID)

	// then
	opts := cmpopts.EquateComparable(datatypes.Date{})
	if diff := cmp.Diff(created, got, opts); diff != "" {
		t.Fatalf("mismatch (-created +got):\n%s", diff)
	}
}

func TestBook_Delete(t *testing.T) {
	f := func(repo *Book, bookID uint64, expectedError error) {
		t.Helper()

		err := repo.Delete(context.Background(), bookID)
		if expectedError == nil {
			if err != nil {
				t.Errorf("Book.Delete() error = %v, expected = %v", err, expectedError)
			}
		} else {
			if err.Error() != expectedError.Error() {
				t.Errorf("Book.Delete() error = %v, expected = %v", err, expectedError)
			}
		}
	}

	// given
	db := setupTestServer(t).DB()
	_ = db.AutoMigrate(&model.Book{})
	repo := NewBook(db)
	created, _ := repo.Create(context.Background(), newBook1())
	bookID := created.ID

	// when: book exists and should be deleted successfully
	f(repo, bookID, nil)

	// when: book doesn't exist and should return ErrRecordNotFound
	f(repo, bookID, gorm.ErrRecordNotFound)
}
