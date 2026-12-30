package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type PlayerTestSuite struct {
	DBTestSuite
}

func TestPlayerSuite(t *testing.T) {
	suite.Run(t, new(PlayerTestSuite))
}

func (s *PlayerTestSuite) TestCreatePlayer() {
	ctx := s.ctx
	pid := "00000000-0000-0000-0000-000000000001"
	roomID := "room1"

	err := CreatePlayer(ctx, pid, roomID, Player{Name: "Alice"})
	require.NoError(s.T(), err)

	player, err := GetPlayer(ctx, pid)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), pid, player.PlayerID)
	assert.Equal(s.T(), roomID, player.RoomID)
	assert.Equal(s.T(), "Alice", player.Name)
	assert.Nil(s.T(), player.PresentID)
}

func (s *PlayerTestSuite) TestGetRoomPlayers() {
	ctx := s.ctx
	roomID := "room-get"

	// Insert two players
	require.NoError(s.T(), CreatePlayer(ctx, "10000000-0000-0000-0000-000000000001", roomID, Player{Name: "Bob"}))
	require.NoError(s.T(), CreatePlayer(ctx, "10000000-0000-0000-0000-000000000002", roomID, Player{Name: "Carol"}))

	players, err := GetRoomPlayers(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), players, 2)

	names := make([]string, len(players))
	for i, p := range players {
		names[i] = p.Name
	}
	assert.ElementsMatch(s.T(), []string{"Bob", "Carol"}, names)
}

func (s *PlayerTestSuite) TestCheckRoomExists() {
	ctx := s.ctx
	roomID := "room-exists"

	// Before any players, room should not exist (no players)
	exists, err := CheckRoomExists(ctx, roomID)
	require.NoError(s.T(), err)
	assert.False(s.T(), exists)

	// Create a player — this also creates the room row
	require.NoError(s.T(), CreatePlayer(ctx, "20000000-0000-0000-0000-000000000001", roomID, Player{Name: "Dave"}))

	exists, err = CheckRoomExists(ctx, roomID)
	require.NoError(s.T(), err)
	assert.True(s.T(), exists)
}

func (s *PlayerTestSuite) TestTakeOrStealPresent() {
	ctx := s.ctx
	roomID := "room-steal"
	player1 := "30000000-0000-0000-0000-000000000001"
	player2 := "30000000-0000-0000-0000-000000000002"
	presentID := "30000000-0000-0000-0000-000000000099"

	require.NoError(s.T(), CreatePlayer(ctx, player1, roomID, Player{Name: "Eve"}))
	require.NoError(s.T(), CreatePlayer(ctx, player2, roomID, Player{Name: "Frank"}))
	// Create a player row for the presentID — the FK on heldPresent
	// requires that the referenced pid exists in the players table.
	require.NoError(s.T(), CreatePlayer(ctx, presentID, roomID, Player{Name: "Present"}))

	// Assign present to player1
	err := TakeOrStealPresent(ctx, player1, presentID)
	require.NoError(s.T(), err)

	p1, err := GetPlayer(ctx, player1)
	require.NoError(s.T(), err)
	require.NotNil(s.T(), p1.PresentID)
	assert.Equal(s.T(), presentID, *p1.PresentID)

	// Steal the present to player2
	err = TakeOrStealPresent(ctx, player2, presentID)
	require.NoError(s.T(), err)

	p1, err = GetPlayer(ctx, player1)
	require.NoError(s.T(), err)
	assert.Nil(s.T(), p1.PresentID)

	p2, err := GetPlayer(ctx, player2)
	require.NoError(s.T(), err)
	require.NotNil(s.T(), p2.PresentID)
	assert.Equal(s.T(), presentID, *p2.PresentID)
}

func (s *PlayerTestSuite) TestGetOrderedRoomPlayers() {
	ctx := s.ctx
	roomID := "room-order"

	p1 := "40000000-0000-0000-0000-000000000001"
	p2 := "40000000-0000-0000-0000-000000000002"
	p3 := "40000000-0000-0000-0000-000000000003"

	require.NoError(s.T(), CreatePlayer(ctx, p1, roomID, Player{Name: "A"}))
	require.NoError(s.T(), CreatePlayer(ctx, p2, roomID, Player{Name: "B"}))
	require.NoError(s.T(), CreatePlayer(ctx, p3, roomID, Player{Name: "C"}))

	players, err := GetOrderedRoomPlayers(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), players, 3)

	// After RandomizePlayerOrder the order will change, but initially
	// they should be in insertion order (playerOrder array append order)
	names := make([]string, len(players))
	for i, p := range players {
		names[i] = p.Name
	}
	assert.Equal(s.T(), []string{"A", "B", "C"}, names)
}