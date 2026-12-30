package db

import (
	"context"
)

// RemovePlayer deletes a player and cascades cleanup of gifts/wrapping/tags.
// Also removes the player from the room's playerOrder array.
func RemovePlayer(c context.Context, pid string) error {
	// 1. Null out any heldPresent references pointing to this player
	_, err := dbpool.Exec(c, "UPDATE players SET heldPresent = NULL WHERE heldPresent = $1::UUID;", pid)
	if err != nil {
		return err
	}

	// 2. Remove the player from their room's playerOrder array (must happen before deleting the player)
	_, err = dbpool.Exec(c, `
		UPDATE room
		SET playerOrder = array_remove(playerOrder, $1::UUID)
		WHERE rid = (SELECT roomid FROM players WHERE pid = $1::UUID);
	`, pid)
	if err != nil {
		return err
	}

	// 3. Delete the player — cascades to wrapping, gifts, tags via FK ON DELETE CASCADE
	_, err = dbpool.Exec(c, "DELETE FROM players WHERE pid = $1::UUID;", pid)
	if err != nil {
		return err
	}

	return nil
}

// SetAsHost moves the given player to position 0 in the room's playerOrder array.
func SetAsHost(c context.Context, pid string) error {
	_, err := dbpool.Exec(c, `
		UPDATE room
		SET playerOrder = (
			SELECT array_agg(p ORDER BY ord)
			FROM (
				SELECT p, ord FROM (
					SELECT unnest(playerOrder) AS p,
					       generate_series(1, array_length(playerOrder, 1)) AS ord
				) inner_sub
				WHERE p != $1::UUID

				UNION ALL

				SELECT $2::UUID AS p, 0 AS ord
			) combined
		)
		WHERE rid = (SELECT roomid FROM players WHERE pid = $1::UUID);
	`, pid, pid)
	return err
}

// DeleteRoom removes the room row and all associated players.
// Player deletion cascades to gifts, wrapping, and tags.
func DeleteRoom(c context.Context, roomID string) error {
	// Delete all players in the room (cascades to gifts/wrapping/tags)
	_, err := dbpool.Exec(c, "DELETE FROM players WHERE roomid = $1;", roomID)
	if err != nil {
		return err
	}

	// Delete the room row
	_, err = dbpool.Exec(c, "DELETE FROM room WHERE rid = $1;", roomID)
	if err != nil {
		return err
	}

	return nil
}