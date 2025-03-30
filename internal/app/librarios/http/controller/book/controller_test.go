package book

import (
	"io"
	"testing"

	"goyave.dev/goyave/v5"
	_ "goyave.dev/goyave/v5/database/dialect/sqlite"
	"goyave.dev/goyave/v5/middleware/parse"
	"goyave.dev/goyave/v5/slog"
	"goyave.dev/goyave/v5/util/testutil"
)

func setupTestServer(t *testing.T) *testutil.TestServer {
	server := testutil.NewTestServer(t, "configs/librarios/config.test.json")
	server.Logger = slog.New(slog.NewHandler(true, io.Discard))
	server.RegisterService(newMockBookService())
	server.RegisterRoutes(func(_ *goyave.Server, r *goyave.Router) {
		r.GlobalMiddleware(&parse.Middleware{})
		r.Controller(NewBookController())
	})
	return server
}
