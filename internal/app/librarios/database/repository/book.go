package repository

import (
	"context"

	"github.com/librarios/librarios-go/internal/app/librarios/database/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"goyave.dev/goyave/v5/database"
	"goyave.dev/goyave/v5/util/errors"
	"goyave.dev/goyave/v5/util/session"
)

type Book struct {
	DB *gorm.DB
}

func NewBook(db *gorm.DB) *Book {
	return &Book{
		DB: db,
	}
}

func (r *Book) Create(ctx context.Context, book *model.Book) (*model.Book, error) {
	db := session.DB(ctx, r.DB).Omit(clause.Associations).Create(&book)
	return book, errors.New(db.Error)
}

func (r *Book) Delete(ctx context.Context, id uint64) error {
	db := session.DB(ctx, r.DB).Delete(&model.Book{ID: id})
	if db.RowsAffected == 0 {
		return errors.New(gorm.ErrRecordNotFound)
	}
	return errors.New(db.Error)
}

func (r *Book) GetByID(_ context.Context, id uint64) (*model.Book, error) {
	var Book *model.Book
	db := r.DB.Where("id", id).First(&Book)
	return Book, errors.New(db.Error)
}

func (r *Book) GetByISBN10(_ context.Context, isbn10 string) (*model.Book, error) {
	var Book *model.Book
	db := r.DB.Where("isbn10", isbn10).First(&Book)
	return Book, errors.New(db.Error)
}

func (r *Book) GetByISBN13(_ context.Context, isbn13 string) (*model.Book, error) {
	var Book *model.Book
	db := r.DB.Where("isbn13", isbn13).First(&Book)
	return Book, errors.New(db.Error)
}

func (r *Book) Paginate(_ context.Context, page int, pageSize int) (*database.Paginator[*model.Book], error) {
	var books []*model.Book
	paginator := database.NewPaginator(r.DB, page, pageSize, &books)
	err := paginator.Find()
	return paginator, err
}

func (r *Book) Update(ctx context.Context, book *model.Book) (*model.Book, error) {
	db := session.DB(ctx, r.DB).Omit(clause.Associations).Save(&book)
	return book, errors.New(db.Error)
}
