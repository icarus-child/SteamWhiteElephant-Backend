package db

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"

	"main/types"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var (
	err    error
	dbpool *pgxpool.Pool
)

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func databaseURL() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(getenv("DB_USER", "postgres"), os.Getenv("POSTGRES_PASSWORD")),
		Host:   net.JoinHostPort(getenv("DB_HOST", "postgres"), getenv("DB_PORT", "5432")),
		Path:   "/" + getenv("DB_NAME", "postgres"),
	}
	return u.String()
}

// TestDatabaseURL returns the database connection URL built from the current
// environment. Tests should set DB_USER, POSTGRES_PASSWORD, DB_HOST, DB_PORT,
// and DB_NAME before calling this.
func TestDatabaseURL() string {
	return databaseURL()
}

// EnsureDatabase connects to the PostgreSQL server and creates the database
// named in the DB_NAME env var (default "postgres") if it does not already
// exist. Call this before SetPoolForTest so that each test package can use
// its own database without races on shared state.
func EnsureDatabase() {
	user := getenv("DB_USER", "postgres")
	password := os.Getenv("POSTGRES_PASSWORD")
	host := getenv("DB_HOST", "localhost")
	port := getenv("DB_PORT", "5432")
	dbName := getenv("DB_NAME", "postgres")

	// Connect to the default "postgres" database to issue CREATE DATABASE.
	maintenanceURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   net.JoinHostPort(host, port),
		Path:   "/postgres",
	}
	conn, err := pgx.Connect(context.Background(), maintenanceURL.String())
	if err != nil {
		panic(fmt.Sprintf("EnsureDatabase: cannot connect to maintenance db: %v", err))
	}
	defer conn.Close(context.Background())

	// CREATE DATABASE cannot run inside a transaction, and it cannot be
	// parameterised, so we must check first then issue raw SQL.
	var exists bool
	err = conn.QueryRow(context.Background(),
		"SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", dbName).Scan(&exists)
	if err != nil {
		panic(fmt.Sprintf("EnsureDatabase: %v", err))
	}
	if !exists {
		_, err = conn.Exec(context.Background(),
			fmt.Sprintf(`CREATE DATABASE "%s"`, dbName))
		if err != nil {
			panic(fmt.Sprintf("EnsureDatabase: CREATE DATABASE %s: %v", dbName, err))
		}
	}
}

// SetPoolForTest replaces the internal connection pool with one created from
// the given URL. This allows tests (even in other packages) to inject a pool.
func SetPoolForTest(url string) {
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		panic(fmt.Sprintf("SetPoolForTest: %v", err))
	}
	dbpool = pool
}

func InitPostgresDB() {
	if err := godotenv.Load(".env"); err != nil {
		log.Printf("no .env file loaded: %v", err)
	}
	databaseUrl := databaseURL()
	// println(databaseUrl)
	dbpool, err = pgxpool.New(context.Background(), databaseUrl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to create connection pool: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()

	// Non-destructive: only creates tables if they don't already exist.
	// This is safe for parallel test execution.
	CreatePlayersTable(ctx)
	CreateGiftsTable(ctx)
	CreateTagsTable(ctx)
	CreateRoomTable(ctx)
	CreateWrappingPaper(ctx)
}

type Room struct {
	Id       string              `json:"id"`
	Players  []Player            `json:"players"`
	Presents []types.PresentJson `json:"presents"`
}

// TruncateAllTables truncates all tables in the correct FK-safe order.
// This is safer than DROP+CREATE for test isolation between packages.
func TruncateAllTables(ctx context.Context) error {
	_, err := dbpool.Exec(ctx, `TRUNCATE wrapping, gifts, tags, players, room CASCADE`)
	return err
}
