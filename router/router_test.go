package router

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"main/db"
	"main/types"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// RouterTestSuite boots the DB and builds the Gin router once for all tests.
type RouterTestSuite struct {
	suite.Suite
	engine *gin.Engine
	ctx    context.Context
}

func (s *RouterTestSuite) SetupSuite() {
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
	// Use a package-specific database so tests in main/router don't race with
	// tests in main/db when run via `go test ./...`.
	os.Setenv("DB_NAME", "test_db_router")

	db.EnsureDatabase()
	db.SetPoolForTest(db.TestDatabaseURL())

	// Create tables once (InitPostgresDB drops+creates, but we want
	// to reuse the same connection; just use the exported init).
	db.InitPostgresDB()

	s.engine = InitRouter()
}

func (s *RouterTestSuite) SetupTest() {
	// Wipe tables between tests for isolation.
	require.NoError(s.T(), db.TruncateAllTables(s.ctx))
}

func (s *RouterTestSuite) TearDownSuite() {}

// --- helpers ---

func (s *RouterTestSuite) doJSON(method, path string, body interface{}) *httptest.ResponseRecorder {
	var req *http.Request
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(s.T(), err)
		req = httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	w := httptest.NewRecorder()
	s.engine.ServeHTTP(w, req)
	return w
}

func (s *RouterTestSuite) assertStatus(w *httptest.ResponseRecorder, code int) {
	assert.Equal(s.T(), code, w.Code, "body: %s", w.Body.String())
}

// --- Player endpoint tests ---

func (s *RouterTestSuite) TestCreatePlayerAndGetPlayer() {
	pid := "a0000000-0000-0000-0000-000000000001"
	roomID := "router-room-1"
	body := db.Player{PlayerID: pid, RoomID: roomID, Name: "Alice"}

	w := s.doJSON("POST", "/player", body)
	s.assertStatus(w, 200)

	w = s.doJSON("GET", "/player?id="+pid, nil)
	s.assertStatus(w, 200)

	var resp map[string]interface{}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), "Alice", resp["name"])
	assert.Equal(s.T(), roomID, resp["roomId"])
}

func (s *RouterTestSuite) TestGetRoomPlayers() {
	roomID := "router-room-2"

	for _, p := range []db.Player{
		{PlayerID: "b0000000-0000-0000-0000-000000000001", RoomID: roomID, Name: "P1"},
		{PlayerID: "b0000000-0000-0000-0000-000000000002", RoomID: roomID, Name: "P2"},
	} {
		w := s.doJSON("POST", "/player", p)
		s.assertStatus(w, 200)
	}

	w := s.doJSON("GET", "/room-players?id="+roomID, nil)
	s.assertStatus(w, 200)

	var resp map[string]interface{}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	players, ok := resp["players"].([]interface{})
	require.True(s.T(), ok)
	assert.Len(s.T(), players, 2)
}

func (s *RouterTestSuite) TestGetOrderedRoomPlayers() {
	roomID := "router-room-3"

	w := s.doJSON("POST", "/player", db.Player{PlayerID: "c0000000-0000-0000-0000-000000000001", RoomID: roomID, Name: "X"})
	s.assertStatus(w, 200)

	w = s.doJSON("GET", "/room-ordered-players?id="+roomID, nil)
	s.assertStatus(w, 200)

	var resp map[string]interface{}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	players, ok := resp["players"].([]interface{})
	require.True(s.T(), ok)
	assert.Len(s.T(), players, 1)
}

// --- Room/session endpoint tests ---

func (s *RouterTestSuite) TestRoomExists() {
	roomID := "router-room-exists"

	// Before creating player — room does not exist
	w := s.doJSON("GET", "/room-exists?id="+roomID, nil)
	s.assertStatus(w, 200)

	var resp map[string]interface{}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), false, resp["exists"])

	// Create player — room should exist now
	w = s.doJSON("POST", "/player", db.Player{PlayerID: "d0000000-0000-0000-0000-000000000001", RoomID: roomID, Name: "Z"})
	s.assertStatus(w, 200)

	w = s.doJSON("GET", "/room-exists?id="+roomID, nil)
	s.assertStatus(w, 200)
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), true, resp["exists"])
}

func (s *RouterTestSuite) TestStartRoomAndTurnIndex() {
	roomID := "router-room-start"

	// Create a player so the room exists
	w := s.doJSON("POST", "/player", db.Player{PlayerID: "e0000000-0000-0000-0000-000000000001", RoomID: roomID, Name: "R1"})
	s.assertStatus(w, 200)

	// Check room not started
	w = s.doJSON("GET", "/room-started?id="+roomID, nil)
	s.assertStatus(w, 200)
	var resp map[string]interface{}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), false, resp["started"])

	// Start the room
	w = s.doJSON("POST", "/start-room?id="+roomID, nil)
	s.assertStatus(w, 200)

	w = s.doJSON("GET", "/room-started?id="+roomID, nil)
	s.assertStatus(w, 200)
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), true, resp["started"])

	// Set turn index
	w = s.doJSON("POST", "/room-turn-index?id="+roomID, IndexRequest{Index: 3})
	s.assertStatus(w, 200)

	w = s.doJSON("GET", "/room-turn-index?id="+roomID, nil)
	s.assertStatus(w, 200)
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(s.T(), float64(3), resp["index"])
}

func (s *RouterTestSuite) TestRandomizePlayerOrder() {
	roomID := "router-room-rand"

	w := s.doJSON("POST", "/player", db.Player{PlayerID: "f0000000-0000-0000-0000-000000000001", RoomID: roomID, Name: "A"})
	s.assertStatus(w, 200)

	w = s.doJSON("POST", "/randomize-player-order?id="+roomID, nil)
	s.assertStatus(w, 200)
}

// --- Gift endpoint tests ---

func (s *RouterTestSuite) TestCreateGiftAndGetRoomPresents() {
	roomID := "router-gift-room"
	pid := "01000000-0000-0000-0000-000000000001"

	w := s.doJSON("POST", "/player", db.Player{PlayerID: pid, RoomID: roomID, Name: "Gifter"})
	s.assertStatus(w, 200)

	present := types.PresentJson{
		GifterId: pid,
		GiftName: "Cool Gift",
		Items: []types.ItemJson{
			{Name: "Item1", SteamId: 730, Tags: []string{"tag1"}},
		},
	}

	w = s.doJSON("POST", "/present", present)
	s.assertStatus(w, 200)

	w = s.doJSON("GET", "/room-presents?id="+roomID, nil)
	s.assertStatus(w, 200)

	var resp map[string]interface{}
	require.NoError(s.T(), json.Unmarshal(w.Body.Bytes(), &resp))
	presents, ok := resp["presents"].([]interface{})
	require.True(s.T(), ok)
	assert.Len(s.T(), presents, 1)
}

func (s *RouterTestSuite) TestTakeOrStealPresent() {
	roomID := "router-steal-room"
	p1 := "02000000-0000-0000-0000-000000000001"
	p2 := "02000000-0000-0000-0000-000000000002"
	presentID := "02000000-0000-0000-0000-000000000099"

	// Create players
	s.doJSON("POST", "/player", db.Player{PlayerID: p1, RoomID: roomID, Name: "P1"})
	s.doJSON("POST", "/player", db.Player{PlayerID: p2, RoomID: roomID, Name: "P2"})
	// Create a player row for the presentID — FK on heldPresent requires it
	s.doJSON("POST", "/player", db.Player{PlayerID: presentID, RoomID: roomID, Name: "Present"})

	// Assign present to p1
	w := s.doJSON("POST", "/take-or-steal-present", TakeRequest{PlayerID: p1, PresentID: presentID})
	s.assertStatus(w, 200)

	// Verify p1 has the present
	w = s.doJSON("GET", "/player-present?id="+p1, nil)
	s.assertStatus(w, 200)

	// Steal it to p2
	w = s.doJSON("POST", "/take-or-steal-present", TakeRequest{PlayerID: p2, PresentID: presentID})
	s.assertStatus(w, 200)
}

func (s *RouterTestSuite) TestTextureRoundTrip() {
	pid := "03000000-0000-0000-0000-000000000001"
	roomID := "router-texture-room"

	// Create player so FK constraint on wrapping.pid is satisfied
	s.doJSON("POST", "/player", db.Player{PlayerID: pid, RoomID: roomID, Name: "TextureUser"})

	// Create texture (raw bytes with X-Player-ID header)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/texture", bytes.NewReader([]byte{1, 2, 3, 4}))
	req.Header.Set("X-Player-ID", pid)
	s.engine.ServeHTTP(w, req)
	assert.Equal(s.T(), 200, w.Code)

	// Get texture
	w = s.doJSON("GET", "/texture?id="+pid, nil)
	assert.Equal(s.T(), 200, w.Code)
	assert.Equal(s.T(), "image/png", w.Header().Get("Content-Type"))
	assert.Equal(s.T(), []byte{1, 2, 3, 4}, w.Body.Bytes())
}

func (s *RouterTestSuite) TestStolenTrackingEndpoints() {
	pid := "04000000-0000-0000-0000-000000000001"
	roomID := "router-stolen-room"

	// Create player so FK constraint on wrapping.pid is satisfied
	s.doJSON("POST", "/player", db.Player{PlayerID: pid, RoomID: roomID, Name: "StolenUser"})

	// Initialize wrapping row via texture creation
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/texture", bytes.NewReader([]byte{9, 9}))
	req.Header.Set("X-Player-ID", pid)
	s.engine.ServeHTTP(w, req)
	assert.Equal(s.T(), 200, w.Code)

	// Check present-stolen-this-round
	w = s.doJSON("GET", "/present-stolen-this-round?id="+pid, nil)
	s.assertStatus(w, 200)

	// Mark as stolen
	w = s.doJSON("POST", "/mark-present-stolen?id="+pid, nil)
	s.assertStatus(w, 200)

	// Increase times stolen
	w = s.doJSON("POST", "/increase-times-stolen?id="+pid, nil)
	s.assertStatus(w, 200)

	// Check times-stolen
	w = s.doJSON("GET", "/times-stolen?id="+pid, nil)
	s.assertStatus(w, 200)
}

func (s *RouterTestSuite) TestResetRound() {
	roomID := "router-reset-room"
	pid := "05000000-0000-0000-0000-000000000001"

	w := s.doJSON("POST", "/player", db.Player{PlayerID: pid, RoomID: roomID, Name: "Reset"})
	s.assertStatus(w, 200)

	// Initialize wrapping row
	w = httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/texture", bytes.NewReader([]byte{5}))
	req.Header.Set("X-Player-ID", pid)
	s.engine.ServeHTTP(w, req)

	w = s.doJSON("POST", "/reset-round?id="+roomID, nil)
	s.assertStatus(w, 200)
}

func TestRouterSuite(t *testing.T) {
	suite.Run(t, new(RouterTestSuite))
}