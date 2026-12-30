package db

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type WrappingTestSuite struct {
	DBTestSuite
}

func TestWrappingSuite(t *testing.T) {
	suite.Run(t, new(WrappingTestSuite))
}

func (s *WrappingTestSuite) TestCreateTextureAndGetTexture() {
	ctx := s.ctx
	pid := "90000000-0000-0000-0000-000000000001"
	roomID := "wrap-room-1"

	// Create player so FK constraint is satisfied
	require.NoError(s.T(), CreatePlayer(ctx, pid, roomID, Player{Name: "WrapUser"}))

	data := []byte{0x89, 0x50, 0x4E, 0x47} // fake PNG header
	err := CreateTexture(ctx, pid, data)
	require.NoError(s.T(), err)

	got, err := GetTexture(ctx, pid)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), data, got)
}

func (s *WrappingTestSuite) TestGiftName() {
	ctx := s.ctx
	pid := "91000000-0000-0000-0000-000000000001"

	// Create player so FK constraint is satisfied
	require.NoError(s.T(), CreatePlayer(ctx, pid, "wrap-room-gift", Player{Name: "GiftUser"}))

	err := CreateGiftName(ctx, pid, "My Present")
	require.NoError(s.T(), err)

	name, err := GetGiftName(ctx, pid)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), "My Present", name)
}

func (s *WrappingTestSuite) TestStolenTracking() {
	ctx := s.ctx
	pid := "92000000-0000-0000-0000-000000000001"

	// Create player so FK constraint on wrapping.pid is satisfied
	require.NoError(s.T(), CreatePlayer(ctx, pid, "wrap-room-stolen", Player{Name: "StolenUser"}))

	// Initialize wrapping row via CreateTexture (which inserts the row)
	err := CreateTexture(ctx, pid, []byte{1, 2, 3})
	require.NoError(s.T(), err)

	// Initially not stolen
	stolen, err := GetPresentStolenThisRound(ctx, pid)
	require.NoError(s.T(), err)
	assert.False(s.T(), stolen)

	// Mark as stolen
	err = MarkPresentStolen(ctx, pid)
	require.NoError(s.T(), err)

	stolen, err = GetPresentStolenThisRound(ctx, pid)
	require.NoError(s.T(), err)
	assert.True(s.T(), stolen)
}

func (s *WrappingTestSuite) TestTimesStolen() {
	ctx := s.ctx
	pid := "93000000-0000-0000-0000-000000000001"

	// Create player so FK constraint on wrapping.pid is satisfied
	require.NoError(s.T(), CreatePlayer(ctx, pid, "wrap-room-times", Player{Name: "TimesUser"}))

	// Initialize wrapping row
	err := CreateTexture(ctx, pid, []byte{4, 5, 6})
	require.NoError(s.T(), err)

	count, err := GetTimesStolen(ctx, pid)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int16(0), count)

	err = IncreaseTimesStolen(ctx, pid)
	require.NoError(s.T(), err)

	count, err = GetTimesStolen(ctx, pid)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int16(1), count)

	err = IncreaseTimesStolen(ctx, pid)
	require.NoError(s.T(), err)

	count, err = GetTimesStolen(ctx, pid)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), int16(2), count)
}