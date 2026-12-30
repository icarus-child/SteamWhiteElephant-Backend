package db

import (
	"context"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// DBTestSuite is the base testify suite for all DB-layer tests.
// It sets up the connection pool once and resets all tables before each test.
type DBTestSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *DBTestSuite) SetupSuite() {
	s.ctx = context.Background()

	// Load .env from the project root so tests use the same credentials as production.
	_ = godotenv.Load("../.env")

	if os.Getenv("DB_USER") == "" {
		os.Setenv("DB_USER", "postgres")
	}
	if os.Getenv("POSTGRES_PASSWORD") == "" {
		t := s.T()
		t.Fatal("POSTGRES_PASSWORD is not set — cannot connect to database")
	}
	if os.Getenv("DB_HOST") == "" {
		os.Setenv("DB_HOST", "localhost")
	}
	if os.Getenv("DB_PORT") == "" {
		os.Setenv("DB_PORT", "5432")
	}
	// Use a package-specific database so tests in main/db don't race with
	// tests in main/router when run via `go test ./...`.
	os.Setenv("DB_NAME", "test_db_pkg")

	EnsureDatabase()
	SetPoolForTest(TestDatabaseURL())

	// Ensure tables exist (idempotent — drops then recreates).
	InitPostgresDB()
}

func (s *DBTestSuite) SetupTest() {
	require.NoError(s.T(), TruncateAllTables(s.ctx))
}

func (s *DBTestSuite) TearDownSuite() {}

func TestDBSuite(t *testing.T) {
	suite.Run(t, new(DBTestSuite))
}