package book

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/librarios/librarios-go/internal/app/librarios/dto"
	"github.com/librarios/librarios-go/internal/app/librarios/service"
	"gorm.io/gorm"
	"goyave.dev/goyave/v5"
	"goyave.dev/goyave/v5/util/typeutil"
)

type Service interface {
	Create(ctx context.Context, addBook *dto.AddBook) (*dto.Book, error)
	Update(ctx context.Context, bookID uint64, addBook *dto.AddBook) (*dto.Book, error)
	GetByID(c context.Context, id uint64) (*dto.Book, error)
	GetByISBN10(c context.Context, isbn10 string) (*dto.Book, error)
	GetByISBN13(c context.Context, isbn13 string) (*dto.Book, error)
}

type Controller struct {
	goyave.Component
	BookService Service
}

func NewBookController() *Controller {
	return &Controller{}
}

func (c *Controller) Init(server *goyave.Server) {
	c.Component.Init(server)
	c.BookService = server.Service(service.Book).(Service)
}

func (c *Controller) RegisterRoutes(router *goyave.Router) {
	subRouter := router.Subrouter("/book")
	subRouter.Post("/", c.Create)
	subRouter.Put("/", c.UpsertMulti)
	subRouter.Get("/{id}", c.Show)
}

// Show
// @Summary Retrieve a book by ID, ISBN10, or ISBN13
// @Description Get details of a book using its ID, ISBN10, or ISBN13.
// @Tags book
// @Accept  json
// @Produce  json
// @Param   id   path    string  true  "Book ID or ISBN10 or ISBN13"
// @Success 200  {object}  dto.Book
// @Failure 404  {object}  nil
// @Router /book/{id} [get]
func (c *Controller) Show(resp *goyave.Response, req *goyave.Request) {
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
// @Tags book
// @Accept  json
// @Produce  json
// @Param   book  body     dto.AddBook  true  "Book information"
// @Success 201  {object}  dto.Book
// @Failure 409  {object}  nil  "Conflict"
// @Failure 400  {object}  nil  "Bad request"
// @Router /book [post]
func (c *Controller) Create(resp *goyave.Response, req *goyave.Request) {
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

// UpsertMulti
// @Summary Upsert multiple book entries
// @Description Upsert multiple books to the library system.
// @Tags book
// @Accept  json
// @Produce  json
// @Param   books  body	 []dto.AddBook  true  "List of books to upsert"
// @Success 200  {object}  dto.UpsertResponse  "Successfully processed the upserts"
// @Failure 400  {object}  nil  "Invalid input"
// @Failure 500  {object}  nil  "Internal server error"
// @Router /book [put]
func (c *Controller) UpsertMulti(resp *goyave.Response, req *goyave.Request) {
	ctx := req.Context()
	addBooks := typeutil.MustConvert[[]*dto.AddBook](req.Data)

	addCount, updateCount := 0, 0
	failedBooks := make([]*dto.AddBook, 0)

	for _, addBook := range addBooks {
		book, err := c.findBook(ctx, addBook.ISBN10, addBook.ISBN13)
		if err != nil {
			slog.Error("failed to find book", "error", err)
			resp.Status(http.StatusInternalServerError)
			return
		}

		if book != nil {
			if _, err := c.BookService.Update(ctx, book.ID, addBook); err != nil {
				failedBooks = append(failedBooks, addBook)
				slog.Error("failed to update book", "error", err)
			} else {
				updateCount++
			}
		} else {
			if _, err := c.BookService.Create(ctx, addBook); err != nil {
				failedBooks = append(failedBooks, addBook)
				slog.Error("failed to add book", "error", err)
			} else {
				addCount++
			}
		}
	}
	resp.JSON(http.StatusOK, dto.UpsertResponse{
		Added:   addCount,
		Updated: updateCount,
		Failed:  failedBooks,
	})
}

// findBook 함수는 ISBN10 또는 ISBN13 값으로 도서를 찾습니다. 하나의 값만 줄 경우 해당 값으로 검색합니다.
func (c *Controller) findBook(ctx context.Context, isbn10, isbn13 string) (*dto.Book, error) {
	if isbn10 != "" {
		if book, err := c.BookService.GetByISBN10(ctx, isbn10); book != nil || err != nil {
			return book, err
		}
	}
	if isbn13 != "" {
		if book, err := c.BookService.GetByISBN13(ctx, isbn13); book != nil || err != nil {
			return book, err
		}
	}
	return nil, nil
}
