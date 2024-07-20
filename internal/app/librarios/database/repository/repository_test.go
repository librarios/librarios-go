package repository

import (
	"database/sql"
	_ "goyave.dev/goyave/v5/database/dialect/sqlite"
	"goyave.dev/goyave/v5/util/testutil"
	"testing"
)

func setupTestServer(t *testing.T) *testutil.TestServer {
	server := testutil.NewTestServer(t, "config.test.json")
	rollback := server.Transaction(&sql.TxOptions{})
	t.Cleanup(rollback)
	return server
}
