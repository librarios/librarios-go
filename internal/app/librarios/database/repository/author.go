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

type Author struct {
	DB *gorm.DB
}

func NewAuthor(db *gorm.DB) *Author {
	return &Author{
		DB: db,
	}
}

func (r *Author) Create(ctx context.Context, author *model.Author) (*model.Author, error) {
	db := session.DB(ctx, r.DB).Omit(clause.Associations).Create(&author)
	return author, errors.New(db.Error)
}

func (r *Author) Delete(ctx context.Context, id uint64) error {
	db := session.DB(ctx, r.DB).Delete(&model.Author{ID: id})
	if db.RowsAffected == 0 {
		return errors.New(gorm.ErrRecordNotFound)
	}
	return errors.New(db.Error)
}

func (r *Author) GetByID(_ context.Context, id uint64) (*model.Author, error) {
	var Author *model.Author
	db := r.DB.Where("id", id).First(&Author)
	return Author, errors.New(db.Error)
}

func (r *Author) Paginate(_ context.Context, page int, pageSize int) (*database.Paginator[*model.Author], error) {
	var authors []*model.Author
	paginator := database.NewPaginator(r.DB, page, pageSize, &authors)
	err := paginator.Find()
	return paginator, err
}

func (r *Author) Update(ctx context.Context, Author *model.Author) (*model.Author, error) {
	db := session.DB(ctx, r.DB).Omit(clause.Associations).Save(&Author)
	return Author, errors.New(db.Error)
}
