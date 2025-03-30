package repository

import (
	"database/sql"
	"testing"

	_ "goyave.dev/goyave/v5/database/dialect/sqlite"
	"goyave.dev/goyave/v5/util/testutil"
)

func setupTestServer(t *testing.T) *testutil.TestServer {
	server := testutil.NewTestServer(t, "configs/librarios/config.test.json")
	rollback := server.Transaction(&sql.TxOptions{})
	t.Cleanup(rollback)
	return server
}
