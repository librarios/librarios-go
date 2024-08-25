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

type User struct {
	DB *gorm.DB
}

func NewUser(db *gorm.DB) *User {
	return &User{
		DB: db,
	}
}

func (r *User) Create(ctx context.Context, user *model.User) (*model.User, error) {
	db := session.DB(ctx, r.DB).Omit(clause.Associations).Create(&user)
	return user, errors.New(db.Error)
}

func (r *User) Delete(ctx context.Context, id uint64) error {
	db := session.DB(ctx, r.DB).Delete(&model.User{ID: id})
	if db.RowsAffected == 0 {
		return errors.New(gorm.ErrRecordNotFound)
	}
	return errors.New(db.Error)
}

func (r *User) GetByID(_ context.Context, id uint64) (*model.User, error) {
	var user *model.User
	db := r.DB.Where("id", id).First(&user)
	return user, errors.New(db.Error)
}

func (r *User) GetByName(_ context.Context, name string) (*model.User, error) {
	var user *model.User
	db := r.DB.Where("name", name).First(&user)
	return user, errors.New(db.Error)
}

func (r *User) Paginate(_ context.Context, page int, pageSize int) (*database.Paginator[*model.User], error) {
	var users []*model.User
	paginator := database.NewPaginator(r.DB, page, pageSize, &users)
	err := paginator.Find()
	return paginator, err
}

func (r *User) Update(ctx context.Context, user *model.User) (*model.User, error) {
	db := session.DB(ctx, r.DB).Omit(clause.Associations).Save(&user)
	return user, errors.New(db.Error)
}
