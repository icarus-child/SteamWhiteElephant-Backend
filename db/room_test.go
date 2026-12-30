package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type RoomTestSuite struct {
	DBTestSuite
}

func TestRoomSuite(t *testing.T) {
	suite.Run(t, new(RoomTestSuite))
}

func (s *RoomTestSuite) TestStartRoom() {
	ctx := s.ctx
	roomID := "room-start"

	// CreatePlayer also inserts the room row
	require.NoError(s.T(), CreatePlayer(ctx, "80000000-0000-0000-0000-000000000001", roomID, Player{Name: "P1"}))

	room, err := GetRoom(ctx, roomID)
	require.NoError(s.T(), err)
	assert.False(s.T(), room.Started)

	err = StartRoom(ctx, roomID)
	require.NoError(s.T(), err)

	room, err = GetRoom(ctx, roomID)
	require.NoError(s.T(), err)
	assert.True(s.T(), room.Started)
}

func (s *RoomTestSuite) TestTurnIndex() {
	ctx := s.ctx
	roomID := "room-turn"

	require.NoError(s.T(), CreatePlayer(ctx, "81000000-0000-0000-0000-000000000001", roomID, Player{Name: "P1"}))

	// Default turn index is 0
	index, err := GetRoomTurnIndex(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int16(0), index)

	err = SetRoomTurnIndex(ctx, roomID, 2)
	require.NoError(s.T(), err)

	index, err = GetRoomTurnIndex(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int16(2), index)
}

func (s *RoomTestSuite) TestRandomizePlayerOrder() {
	ctx := s.ctx
	roomID := "room-rand"

	require.NoError(s.T(), CreatePlayer(ctx, "82000000-0000-0000-0000-000000000001", roomID, Player{Name: "A"}))
	require.NoError(s.T(), CreatePlayer(ctx, "82000000-0000-0000-0000-000000000002", roomID, Player{Name: "B"}))
	require.NoError(s.T(), CreatePlayer(ctx, "82000000-0000-0000-0000-000000000003", roomID, Player{Name: "C"}))

	// Randomize should not error and should keep all players
	err := RandomizePlayerOrder(ctx, roomID)
	require.NoError(s.T(), err)

	players, err := GetOrderedRoomPlayers(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), players, 3)
}