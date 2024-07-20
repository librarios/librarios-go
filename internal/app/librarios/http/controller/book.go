package controller

import (
	"context"
	"github.com/librarios/librarios-go/internal/app/librarios/dto"
	"github.com/librarios/librarios-go/internal/app/librarios/service"
	"goyave.dev/goyave/v5"
	"net/http"
	"strconv"
)

type BookService interface {
	Add(ctx context.Context, addBook *dto.AddBook) (*dto.Book, error)
	GetByID(c context.Context, id uint64) (*dto.Book, error)
	GetByISBN10(c context.Context, isbn10 string) (*dto.Book, error)
	GetByISBN13(c context.Context, isbn13 string) (*dto.Book, error)
}

type BookController struct {
	goyave.Component
	BookService BookService
}

func (c *BookController) Init(server *goyave.Server) {
	c.Component.Init(server)
	c.BookService = server.Service(service.Book).(BookService)
}

func (c *BookController) RegisterRoutes(router *goyave.Router) {
	subRouter := router.Subrouter("/books")
	subRouter.Get("/{id}", c.GetByID)
}

func (c *BookController) GetByID(resp *goyave.Response, req *goyave.Request) {
	paramId := req.RouteParams["id"]
	switch len(paramId) {
	case 10:
		book, err := c.BookService.GetByISBN10(req.Context(), paramId)
		if resp.WriteDBError(err) {
			return
		}
		resp.JSON(http.StatusOK, book)
	case 13:
		book, err := c.BookService.GetByISBN13(req.Context(), paramId)
		if resp.WriteDBError(err) {
			return
		}
		resp.JSON(http.StatusOK, book)
	default:
		id, err := strconv.ParseUint(paramId, 10, 64)
		if err != nil {
			resp.Status(http.StatusNotFound)
			return
		}
		book, err := c.BookService.GetByID(req.Context(), id)
		if resp.WriteDBError(err) {
			return
		}
		resp.JSON(http.StatusOK, book)
	}
}
