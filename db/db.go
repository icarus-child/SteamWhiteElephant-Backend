package db

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"

	"main/types"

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

	DeletePlayersTable(ctx)
	DeleteGiftsTable(ctx)
	DeleteTagsTable(ctx)
	DeleteRoomTable(ctx)
	DeleteWrappingPaper(ctx)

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
