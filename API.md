# API Reference

Base URL: `http://<host>:3333`

All request and response bodies are JSON (unless otherwise noted). All query parameters use the `id` key unless stated otherwise.

---

## Player Endpoints

### GET `/player`

Retrieve a single player by ID.

**Query Parameters**

| Param | Type   | Description   |
|-------|--------|---------------|
| `id`  | string | Player UUID   |

**Response (200)**

```json
{
  "name": "Alice",
  "roomId": "abc-123",
  "error": null
}
```

**Response (400)**

```json
{
  "name": null,
  "room": null,
  "error": "no rows in result set"
}
```

---

### GET `/room-players`

List all players in a room (unordered).

**Query Parameters**

| Param | Type   | Description |
|-------|--------|-------------|
| `id`  | string | Room ID     |

**Response (200)**

```json
{
  "error": null,
  "players": [
    {
      "playerId": "uuid-1",
      "roomId": "abc-123",
      "name": "Alice",
      "presentId": null
    }
  ]
}
```

---

### GET `/room-ordered-players`

List all players in a room ordered by the room's `playerOrder` array (the turn order).

**Query Parameters**

| Param | Type   | Description |
|-------|--------|-----------

| `id`  | string | Room ID     |

**Response (200)**

```json
{
  "error": null,
  "players": [
    {
      "playerId": "uuid-1",
      "roomId": "abc-123",
      "name": "Alice",
      "presentId": null
    }
  ]
}
```

---

### POST `/player`

Create a new player and join them to a room. Automatically creates the room if it does not exist and appends the player to the room's turn order.

**Request Body**

```json
{
  "playerId": "uuid-1",
  "roomId": "abc-123",
  "name": "Alice"
}
```

**Response (200)**

```json
{
  "error": null
}
```

---

## Room / Session Endpoints

### GET `/room-exists`

Check whether at least one player exists in the given room.

**Query Parameters**

| Param | Type   | Description      |
|-------|--------|------------------|
| `id`  | string | Room ID          |

**Response (200)**

```json
{
  "exists": true,
  "error": null
}
```

---

### GET `/room-started`

Check whether the room has been started (game in progress).

**Query Parameters**

| Param | Type   | Description |
|-------|--------|-------------|
| `id`  | string | Room ID     |

**Response (200)**

```json
{
  "started": true,
  "error": null
}
```

---

### POST `/start-room`

Mark a room as started, signalling that the game is in progress.

**Query Parameters**

| Param | Type   | Description |
|-------|--------|-------------|
| `id`  | string | Room ID     |

**Response (200)**

```json
{
  "error": null
}
```

---

### GET `/room-turn-index`

Get the current turn index for a room.

**Query Parameters**

| Param | Type   | Description |
|-------|--------|-------------|
| `id`  | string | Room ID     |

**Response (200)**

```json
{
  "index": 0,
  "error": null
}
```

---

### POST `/room-turn-index`

Set the current turn index for a room.

**Query Parameters**

| Param | Type   | Description |
|-------|--------|-------------|
| `id`  | string | Room ID     |

**Request Body**

```json
{
  "index": 3
}
```

**Response (200)**

```json
{
  "error": null
}
```

---

### POST `/randomize-player-order`

Shuffle the player order for a room.

**Query Parameters**

| Param | Type   | Description |
|-------|--------|-------------|
| `id`  | string | Room ID     |

**Response (200)**

```json
{
  "error": null
}
```

---

## Gift / Present Endpoints

### POST `/present`

Create a new gift (present) containing one or more items for a gifter. Also creates the wrapping paper record with the gift name.

**Request Body**

```json
{
  "gifterId": "uuid-1",
  "giftName": "Mystery Box",
  "items": [
    {
      "name": "Super Game",
      "gameId": 12345,
      "tags": ["action", "rpg"]
    }
  ]
}
```

**Response (200)**

```json
{
  "error": null
}
```

---

### GET `/room-presents`

Get all presents/gifts in a room, grouped by gifter.

**Query Parameters**

| Param | Type   | Description |
|-------|--------|-------------|
| `id`  | string | Room ID     |

**Response (200)**

```json
{
  "presents": [
    {
      "gifter": "uuid-1",
      "steamId": 12345,
      "name": "Super Game",
      "tags": ["action", "rpg"]
    }
  ],
  "error": null
}
```

---

### GET `/player-present`

Get the present held by a specific player.

**Query Parameters**

| Param | Type   | Description   |
|-------|--------|---------------|
| `id`  | string | Player UUID   |

**Response (200)**

```json
{
  "present": null,
  "error": null
}
```

If the player holds a present:

```json
{
  "present": {
    "gifter": "uuid-1",
    "steamId": 12345,
    "name": "Super Game",
    "tags": ["action", "rpg"]
  },
  "error": null
}
```

---

### POST `/take-or-steal-present`

Transfer a present from its current holder to another player (or assign it if unowned).

**Request Body**

```json
{
  "playerId": "uuid-2",
  "presentId": "uuid-present"
}
```

**Response (200)**

```json
{
  "error": null
}
```

---

### GET `/present-stolen-this-round`

Check whether a present has been stolen during the current round.

**Query Parameters**

| Param | Type   | Description   |
|-------|--------|---------------|
| `id`  | string | Player UUID   |

**Response (200)**

```json
{
  "opened": false,
  "error": null
}
```

---

### POST `/mark-present-stolen`

Mark a present as stolen for the current round.

**Query Parameters**

| Param | Type   | Description   |
|-------|--------|---------------|
| `id`  | string | Player UUID   |

**Response (200)**

```json
{
  "error": null
}
```

---

### GET `/times-stolen`

Get how many times a present has been stolen overall.

**Query Parameters**

| Param | Type   | Description   |
|-------|--------|---------------|
| `id`  | string | Player UUID   |

**Response (200)**

```json
{
  "timesStolen": 3,
  "error": null
}
```

---

### POST `/increase-times-stolen`

Increment the "times stolen" counter for a present.

**Query Parameters**

| Param | Type   | Description   |
|-------|--------|---------------|
| `id`  | string | Player UUID   |

**Response (200)**

```json
{
  "error": null
}
```

---

### POST `/reset-round`

Reset the round state for all presents in a room — clears the `stolenThisRound` flag.

**Query Parameters**

| Param | Type   | Description |
|-------|--------|-------------|
| `id`  | string | Room ID     |

**Response (200)**

```json
{
  "error": null
}
```

---

## Texture Endpoints

### POST `/texture`

Upload a PNG texture image for a player's wrapping paper. The raw image bytes are sent as the request body.

**Headers**

| Header        | Type   | Description        |
|---------------|--------|--------------------|
| `X-Player-ID` | string | Player UUID        |

**Request Body**

Raw binary image data (e.g. PNG bytes).

**Response (200)**

```json
{
  "ok": true
}
```

---

### GET `/texture`

Retrieve the PNG texture image for a player's wrapping paper.

**Query Parameters**

| Param | Type   | Description   |
|-------|--------|---------------|
| `id`  | string | Player UUID   |

**Response (200)**

Returns raw PNG image bytes.

Response headers:
- `Content-Type: image/png`
- `Content-Disposition: inline; filename=texture.png`

**Response (400)**

```json
{
  "error": "no rows in result set"
}
```
