package controller

import (
	"goyave.dev/goyave/v5"
	_ "goyave.dev/goyave/v5/database/dialect/sqlite"
	"goyave.dev/goyave/v5/util/testutil"
	"testing"
)

func setupTestServer(t *testing.T) *testutil.TestServer {
	server := testutil.NewTestServer(t, "config.test.json")
	server.RegisterService(newMockBookService())
	server.RegisterRoutes(func(_ *goyave.Server, r *goyave.Router) {
		r.Controller(&BookController{})
	})
	return server
}
