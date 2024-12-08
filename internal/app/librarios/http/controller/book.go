package controller

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/librarios/librarios-go/internal/app/librarios/dto"
	"github.com/librarios/librarios-go/internal/app/librarios/service"
	"gorm.io/gorm"
	"goyave.dev/goyave/v5"
	"goyave.dev/goyave/v5/util/typeutil"
)

type BookService interface {
	Create(ctx context.Context, addBook *dto.AddBook) (*dto.Book, error)
	GetByID(c context.Context, id uint64) (*dto.Book, error)
	GetByISBN10(c context.Context, isbn10 string) (*dto.Book, error)
	GetByISBN13(c context.Context, isbn13 string) (*dto.Book, error)
}

type BookController struct {
	goyave.Component
	BookService BookService
}

func NewBookController() *BookController {
	return &BookController{}
}

func (c *BookController) Init(server *goyave.Server) {
	c.Component.Init(server)
	c.BookService = server.Service(service.Book).(BookService)
}

func (c *BookController) RegisterRoutes(router *goyave.Router) {
	subRouter := router.Subrouter("/books")
	subRouter.Post("/", c.Create)
	subRouter.Get("/{id}", c.Show)
}

// Show
// @Summary Retrieve a book by ID, ISBN10, or ISBN13
// @Description Get details of a book using its ID, ISBN10, or ISBN13.
// @Tags books
// @Accept  json
// @Produce  json
// @Param   id   path    string  true  "Book ID or ISBN10 or ISBN13"
// @Success 200  {object}  dto.Book
// @Failure 404  {object}  nil
// @Router /books/{id} [get]
func (c *BookController) Show(resp *goyave.Response, req *goyave.Request) {
	id := req.RouteParams["id"]
	var book *dto.Book
	var err error

	switch len(id) {
	case 10:
		isbn10 := id
		book, err = c.BookService.GetByISBN10(req.Context(), isbn10)
	case 13:
		isbn13 := id
		book, err = c.BookService.GetByISBN13(req.Context(), isbn13)
	default:
		id, err := strconv.ParseUint(id, 10, 64)
		if err != nil {
			resp.Status(http.StatusNotFound)
			return
		}
		book, err = c.BookService.GetByID(req.Context(), id)
	}

	// 에러 타입 확인
	if resp.WriteDBError(err) {
		return
	}

	if book == nil {
		resp.JSON(http.StatusNotFound, nil)
	} else {
		resp.JSON(http.StatusOK, book)
	}
}

// Create
// @Summary Create a new book entry
// @Description Add a new book to the library system.
// @Tags books
// @Accept  json
// @Produce  json
// @Param   book  body     dto.AddBook  true  "Book information"
// @Success 201  {object}  dto.Book
// @Failure 409  {object}  nil  "Conflict"
// @Failure 400  {object}  nil  "Bad request"
// @Router /books [post]
func (c *BookController) Create(resp *goyave.Response, req *goyave.Request) {
	addBook := typeutil.MustConvert[*dto.AddBook](req.Data)
	book, err := c.BookService.Create(req.Context(), addBook)
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			resp.Status(http.StatusConflict)
		} else {
			resp.Error(err)
		}
		return
	}
	resp.JSON(http.StatusCreated, book)
}
