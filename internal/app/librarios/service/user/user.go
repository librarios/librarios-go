package user

import (
	"context"

	"github.com/librarios/librarios-go/internal/app/librarios/database/model"
	"github.com/librarios/librarios-go/internal/app/librarios/service"
	"goyave.dev/goyave/v5/slog"
	"goyave.dev/goyave/v5/util/session"
)

type Repository interface {
	Create(ctx context.Context, user *model.User) (*model.User, error)
	Delete(ctx context.Context, id uint64) error
	GetByID(ctx context.Context, id uint64) (*model.User, error)
	GetByName(ctx context.Context, name string) (*model.User, error)
	Update(ctx context.Context, user *model.User) (*model.User, error)
}

type Service struct {
	Logger  *slog.Logger
	Repo    Repository
	Session session.Session
}

func NewService(session session.Session, logger *slog.Logger, repo Repository) *Service {
	return &Service{
		Logger:  logger,
		Repo:    repo,
		Session: session,
	}
}

func (s *Service) Name() string {
	return service.User
}
