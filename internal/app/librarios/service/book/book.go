package book

import (
	"context"

	"github.com/librarios/librarios-go/internal/app/librarios/database/model"
	"github.com/librarios/librarios-go/internal/app/librarios/dto"
	"github.com/librarios/librarios-go/internal/app/librarios/service"
	"goyave.dev/goyave/v5/slog"
	"goyave.dev/goyave/v5/util/errors"
	"goyave.dev/goyave/v5/util/session"
	"goyave.dev/goyave/v5/util/typeutil"
)

type AuthorRepository interface {
	Create(ctx context.Context, author *model.Author) (*model.Author, error)
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*model.Author, error)
	Update(ctx context.Context, Book *model.Author) (*model.Author, error)
}

type Repository interface {
	Create(ctx context.Context, book *model.Book) (*model.Book, error)
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*model.Book, error)
	GetByISBN10(ctx context.Context, isbn10 string) (*model.Book, error)
	GetByISBN13(ctx context.Context, isbn13 string) (*model.Book, error)
	Update(ctx context.Context, book *model.Book) (*model.Book, error)
}

type Service struct {
	Logger     *slog.Logger
	AuthorRepo AuthorRepository
	Repo       Repository
	Session    session.Session
}

func NewService(
	session session.Session,
	logger *slog.Logger,
	authorRepo AuthorRepository,
	repo Repository,
) *Service {
	return &Service{
		Logger:     logger,
		AuthorRepo: authorRepo,
		Repo:       repo,
		Session:    session,
	}
}

func (s *Service) Create(ctx context.Context, addBook *dto.AddBook) (*dto.Book, error) {
	book := typeutil.Copy(&model.Book{}, addBook)
	if added, err := s.Repo.Create(ctx, book); err != nil {
		return nil, errors.New(err)
	} else {
		return typeutil.Copy(&dto.Book{}, added), nil
	}
}

func (s *Service) GetByID(ctx context.Context, id uint64) (*dto.Book, error) {
	if book, err := s.Repo.GetByID(ctx, id); err != nil {
		return nil, err
	} else {
		return typeutil.Copy(&dto.Book{}, book), nil
	}
}

func (s *Service) GetByISBN10(ctx context.Context, isbn10 string) (*dto.Book, error) {
	if book, err := s.Repo.GetByISBN10(ctx, isbn10); err != nil {
		return nil, err
	} else {
		return typeutil.Copy(&dto.Book{}, book), nil
	}
}

func (s *Service) GetByISBN13(ctx context.Context, isbn13 string) (*dto.Book, error) {
	if book, err := s.Repo.GetByISBN13(ctx, isbn13); err != nil {
		return nil, err
	} else {
		return typeutil.Copy(&dto.Book{}, book), nil
	}
}

func (s *Service) Update(ctx context.Context, bookID uint64, addBook *dto.AddBook) (*dto.Book, error) {
	// TODO
	return nil, nil
}

func (s *Service) Name() string {
	return service.Book
}
