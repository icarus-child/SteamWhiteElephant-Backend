package db

import (
	"testing"

	"main/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type GiftTestSuite struct {
	DBTestSuite
}

func TestGiftSuite(t *testing.T) {
	suite.Run(t, new(GiftTestSuite))
}

func (s *GiftTestSuite) TestCreateGiftAndTags() {
	ctx := s.ctx
	roomID := "gift-room-1"
	gifterPID := "50000000-0000-0000-0000-000000000001"

	// Create the room and gifter player
	require.NoError(s.T(), CreatePlayer(ctx, gifterPID, roomID, Player{Name: "Gifter"}))

	gift := types.Gift{
		GifterID: gifterPID,
		SteamID:  730,
		Name:     "CS2 Skin",
		Tags:     []string{"rifle", "rare"},
	}
	err := CreateGift(ctx, gift)
	require.NoError(s.T(), err)

	// Verify tags were stored
	tags, err := GetGiftTags(ctx, gifterPID, 730)
	require.NoError(s.T(), err)
	assert.Equal(s.T(), []string{"rifle", "rare"}, tags)
}

func (s *GiftTestSuite) TestGetRoomGifts() {
	ctx := s.ctx
	roomID := "gift-room-2"
	gifterPID := "60000000-0000-0000-0000-000000000001"

	require.NoError(s.T(), CreatePlayer(ctx, gifterPID, roomID, Player{Name: "Gifter2"}))

	gift1 := types.Gift{GifterID: gifterPID, SteamID: 440, Name: "TF2 Item", Tags: []string{"hat"}}
	gift2 := types.Gift{GifterID: gifterPID, SteamID: 570, Name: "Dota Item", Tags: []string{"courier"}}

	require.NoError(s.T(), CreateGift(ctx, gift1))
	require.NoError(s.T(), CreateGift(ctx, gift2))

	gifts, err := GetRoomGifts(ctx, roomID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), gifts, 2)
}

func (s *GiftTestSuite) TestGetPlayerHeldGifts() {
	ctx := s.ctx
	roomID := "held-room"
	gifterPID := "70000000-0000-0000-0000-000000000001"
	holderPID := "70000000-0000-0000-0000-000000000002"
	presentID := "70000000-0000-0000-0000-000000000099"

	require.NoError(s.T(), CreatePlayer(ctx, gifterPID, roomID, Player{Name: "Gifter3"}))
	require.NoError(s.T(), CreatePlayer(ctx, holderPID, roomID, Player{Name: "Holder"}))
	// Create a player row for the presentID — the FK on heldPresent
	// requires that the referenced pid exists in the players table.
	require.NoError(s.T(), CreatePlayer(ctx, presentID, roomID, Player{Name: "Present"}))

	// The gift's GifterID becomes gifts.pid; GetPlayerHeldGifts looks for
	// gifts where g.pid matches the holder's heldPresent. So the gift must
	// be created with presentID as the GifterID (not gifterPID).
	gift := types.Gift{GifterID: presentID, SteamID: 730, Name: "AK Skin", Tags: []string{"rifle"}}
	require.NoError(s.T(), CreateGift(ctx, gift))

	// Assign present to holder
	err := TakeOrStealPresent(ctx, holderPID, presentID)
	require.NoError(s.T(), err)

	gifts, err := GetPlayerHeldGifts(ctx, holderPID)
	require.NoError(s.T(), err)
	assert.Len(s.T(), gifts, 1)
	assert.Equal(s.T(), "AK Skin", gifts[0].Name)
}