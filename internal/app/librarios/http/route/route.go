package route

import (
	"net/http"

	"github.com/librarios/librarios-go/internal/app/librarios/http/controller"
	"github.com/librarios/librarios-go/internal/app/librarios/http/status"
	"goyave.dev/goyave/v5"
	"goyave.dev/goyave/v5/cors"
	"goyave.dev/goyave/v5/middleware/parse"
)

func Register(router *goyave.Router) {
	router.CORS(cors.Default())
	router.GlobalMiddleware(&parse.Middleware{})
	router.Controller(&controller.BookController{})
	router.StatusHandler(&status.ErrorHandler{}, http.StatusInternalServerError)
}
