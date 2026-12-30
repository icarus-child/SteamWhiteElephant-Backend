package db

import (
	"testing"

	"main/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type LobbyTestSuite struct {
	DBTestSuite
}

func TestLobbySuite(t *testing.T) {
	suite.Run(t, new(LobbyTestSuite))
}

func (s *LobbyTestSuite) TestRemovePlayer() {
	ctx := s.ctx
	// Create two players in a room
	pid1 := "aa000000-0000-0000-0000-000000000001"
	pid2 := "aa000000-0000-0000-0000-000000000002"
	roomID := "lobby-test-room"

	require.NoError(s.T(), CreatePlayer(ctx, pid1, roomID, Player{Name: "Alice"}))
	require.NoError(s.T(), CreatePlayer(ctx, pid2, roomID, Player{Name: "Bob"}))

	// Verify both exist
	players, err := GetRoomPlayers(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), players, 2)

	// Remove player 1
	require.NoError(s.T(), RemovePlayer(ctx, pid1))

	// Verify only player 2 remains
	players, err = GetRoomPlayers(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), players, 1)
	assert.Equal(s.T(), pid2, players[0].PlayerID)

	// Verify playerOrder no longer contains pid1
	orderedPlayers, err := GetOrderedRoomPlayers(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), orderedPlayers, 1)
	assert.Equal(s.T(), pid2, orderedPlayers[0].PlayerID)
}

func (s *LobbyTestSuite) TestRemovePlayerCascades() {
	ctx := s.ctx
	// Create a player and verify their data is cleaned up
	pid := "bb000000-0000-0000-0000-000000000001"
	roomID := "cascade-room"

	require.NoError(s.T(), CreatePlayer(ctx, pid, roomID, Player{Name: "Alice"}))

	// Create wrapping for this player
	require.NoError(s.T(), CreateTexture(ctx, pid, []byte("fake-png")))

	// Verify wrapping exists
	tex, err := GetTexture(ctx, pid)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), []byte("fake-png"), tex)

	// Remove the player
	require.NoError(s.T(), RemovePlayer(ctx, pid))

	// Verify wrapping was cascaded away (no rows)
	_, err = GetTexture(ctx, pid)
	s.Error(err) // should be "no rows"
}

func (s *LobbyTestSuite) TestRemovePlayerNullsHeldPresent() {
	ctx := s.ctx
	// Create two players, player2 holds a present from player1
	pid1 := "cc000000-0000-0000-0000-000000000001"
	pid2 := "cc000000-0000-0000-0000-000000000002"
	roomID := "held-present-room"

	require.NoError(s.T(), CreatePlayer(ctx, pid1, roomID, Player{Name: "Alice"}))
	require.NoError(s.T(), CreatePlayer(ctx, pid2, roomID, Player{Name: "Bob"}))

	// Assign present (pid2 holds a present whose heldPresent points to pid1)
	err := TakeOrStealPresent(ctx, pid2, pid1)
	require.NoError(s.T(), err)

	// Verify player2 holds present
	player, err := GetPlayer(ctx, pid2)
	require.NoError(s.T(), err)
	require.NotNil(s.T(), player.PresentID)
	assert.Equal(s.T(), pid1, *player.PresentID)

	// Remove player1
	require.NoError(s.T(), RemovePlayer(ctx, pid1))

	// Verify player2's heldPresent is now null
	player, err = GetPlayer(ctx, pid2)
	require.NoError(s.T(), err)
	assert.Nil(s.T(), player.PresentID)
}

func (s *LobbyTestSuite) TestRemovePlayerIdempotent() {
	ctx := s.ctx
	// Removing a non-existent player should not error
	err := RemovePlayer(ctx, "dd000000-0000-0000-0000-000000000001")
	require.NoError(s.T(), err)
}

func (s *LobbyTestSuite) TestSetAsHost() {
	ctx := s.ctx
	// Create three players in order: A, B, C
	pidA := "ee000000-0000-0000-0000-000000000001"
	pidB := "ee000000-0000-0000-0000-000000000002"
	pidC := "ee000000-0000-0000-0000-000000000003"
	roomID := "host-room"

	require.NoError(s.T(), CreatePlayer(ctx, pidA, roomID, Player{Name: "A"}))
	require.NoError(s.T(), CreatePlayer(ctx, pidB, roomID, Player{Name: "B"}))
	require.NoError(s.T(), CreatePlayer(ctx, pidC, roomID, Player{Name: "C"}))

	// Default order should be A, B, C
	ordered, err := GetOrderedRoomPlayers(ctx, roomID)
	require.NoError(s.T(), err)
	require.Len(s.T(), ordered, 3)
	assert.Equal(s.T(), pidA, ordered[0].PlayerID)
	assert.Equal(s.T(), pidB, ordered[1].PlayerID)
	assert.Equal(s.T(), pidC, ordered[2].PlayerID)

	// Set C as host — should be moved to front
	require.NoError(s.T(), SetAsHost(ctx, pidC))

	ordered, err = GetOrderedRoomPlayers(ctx, roomID)
	require.NoError(s.T(), err)
	require.Len(s.T(), ordered, 3)
	assert.Equal(s.T(), pidC, ordered[0].PlayerID)
	// B and A remain but in some order
	assert.Equal(s.T(), pidA, ordered[1].PlayerID)
	assert.Equal(s.T(), pidB, ordered[2].PlayerID)
}

func (s *LobbyTestSuite) TestSetAsHostAlreadyHost() {
	ctx := s.ctx
	// Setting the first player as host should be a no-op (no error)
	pidA := "ff000000-0000-0000-0000-000000000001"
	pidB := "ff000000-0000-0000-0000-000000000002"
	roomID := "already-host-room"

	require.NoError(s.T(), CreatePlayer(ctx, pidA, roomID, Player{Name: "A"}))
	require.NoError(s.T(), CreatePlayer(ctx, pidB, roomID, Player{Name: "B"}))

	// A is already host
	require.NoError(s.T(), SetAsHost(ctx, pidA))

	ordered, err := GetOrderedRoomPlayers(ctx, roomID)
	require.NoError(s.T(), err)
	require.Len(s.T(), ordered, 2)
	assert.Equal(s.T(), pidA, ordered[0].PlayerID)
	assert.Equal(s.T(), pidB, ordered[1].PlayerID)
}

func (s *LobbyTestSuite) TestDeleteRoom() {
	ctx := s.ctx
	// Create a room with players
	pid1 := "11000000-0000-0000-0000-000000000001"
	pid2 := "11000000-0000-0000-0000-000000000002"
	roomID := "delete-me"

	require.NoError(s.T(), CreatePlayer(ctx, pid1, roomID, Player{Name: "Alice"}))
	require.NoError(s.T(), CreatePlayer(ctx, pid2, roomID, Player{Name: "Bob"}))

	// Room exists
	exists, err := CheckRoomExists(ctx, roomID)
	require.NoError(s.T(), err)
	assert.True(s.T(), exists)

	// Delete the room
	require.NoError(s.T(), DeleteRoom(ctx, roomID))

	// Room should no longer exist
	exists, err = CheckRoomExists(ctx, roomID)
	require.NoError(s.T(), err)
	assert.False(s.T(), exists)

	// Players should be gone
	players, err := GetRoomPlayers(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), players, 0)
}

func (s *LobbyTestSuite) TestDeleteRoomIdempotent() {
	ctx := s.ctx
	// Deleting a non-existent room should not error
	err := DeleteRoom(ctx, "nonexistent-room")
	require.NoError(s.T(), err)
}

func (s *LobbyTestSuite) TestDeleteRoomCascadesGifts() {
	ctx := s.ctx
	// Create a player with a gift
	pid := "22000000-0000-0000-0000-000000000001"
	roomID := "cascade-gift-room"

	require.NoError(s.T(), CreatePlayer(ctx, pid, roomID, Player{Name: "Alice"}))

	// Create a gift for this player
	gift := types.Gift{
		GifterID: pid,
		SteamID:  12345,
		Name:     "Test Gift",
		Tags:     []string{"fun"},
	}
	require.NoError(s.T(), CreateGift(ctx, gift))

	// Verify gifts exist
	gifts, err := GetRoomGifts(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), gifts, 1)

	// Delete room
	require.NoError(s.T(), DeleteRoom(ctx, roomID))

	// Gifts should be gone
	gifts, err = GetRoomGifts(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), gifts, 0)
}