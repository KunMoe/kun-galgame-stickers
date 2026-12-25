-- name: GetSticker :one
SELECT * FROM sticker WHERE id = $1;

-- name: ListStickersByIDs :many
SELECT * FROM sticker WHERE id = ANY(@ids::uuid[]);

-- name: ListStickersByPacks :many
SELECT * FROM sticker
WHERE pack_id = ANY(@pack_ids::uuid[])
ORDER BY pack_id, position;

-- ListStickersByCharacter backs the character page. Newest first, because a
-- character with many stickers should lead with what was added last.

-- name: ListStickersByCharacter :many
SELECT * FROM sticker
WHERE catalog_character_id = @character_id::bigint
ORDER BY created_at DESC, id DESC
LIMIT @row_limit::integer;

-- ListPackWorkNames returns the catalog game names a pack's stickers carry,
-- one row per distinct game, for the pack's search column.

-- name: ListPackWorkNames :many
SELECT DISTINCT catalog_work_name FROM sticker
WHERE pack_id = $1 AND catalog_work_id IS NOT NULL;

-- name: CountRecentStickersByOwner :one
SELECT count(*) FROM sticker
JOIN pack ON pack.id = sticker.pack_id
WHERE pack.owner_uid = @owner_uid AND sticker.created_at >= @since;

-- name: GetPackOccupancy :one
SELECT count(*) AS stickers, coalesce(max(position), 0)::integer AS last_position
FROM sticker WHERE pack_id = $1;

-- name: CreateSticker :one
INSERT INTO sticker (
  pack_id, position, image_hash, width, height, game, character_name, vndb_id, note,
  catalog_work_id, catalog_work_name, catalog_work_rating,
  catalog_character_id, catalog_character_name, catalog_character_image
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING *;

-- name: UpdateStickerDetails :one
UPDATE sticker SET
  game                    = $2,
  character_name          = $3,
  vndb_id                 = $4,
  note                    = $5,
  catalog_work_id         = $6,
  catalog_work_name       = $7,
  catalog_work_rating     = $8,
  catalog_character_id    = $9,
  catalog_character_name  = $10,
  catalog_character_image = $11,
  updated_at              = now()
WHERE id = $1
RETURNING *;

-- name: DeleteSticker :execrows
DELETE FROM sticker WHERE id = @id AND pack_id = @pack_id;

-- name: ListPackStickerIDs :many
SELECT id FROM sticker WHERE pack_id = $1;

-- Positions are unique per pack, so assigning 1..n directly collides with the
-- rows that still hold those numbers. VacatePositions moves them out of range
-- first.

-- name: VacatePositions :exec
UPDATE sticker SET position = -position WHERE pack_id = $1;

-- name: AssignPositions :exec
UPDATE sticker SET position = array_position(@ids::uuid[], id)
WHERE pack_id = @pack_id;

-- name: ListImageHashes :many
SELECT DISTINCT image_hash FROM sticker WHERE image_hash <> '';

-- ListAvatarPoolHashes returns the curated avatar fallback pool in slot order.
--
-- The join is the safety property, not an optimization: only stickers in a
-- PUBLISHED, OFFICIAL pack may be the default avatar of an account that has
-- none. Hiding a pack drops its stickers out of the pool on the next read, and
-- nothing an arbitrary uploader can do puts an image in front of 119k people
-- who never chose it.

-- name: ListAvatarPoolHashes :many
SELECT sticker.image_hash FROM sticker
JOIN pack ON pack.id = sticker.pack_id
WHERE sticker.avatar_pool_slot IS NOT NULL
  AND sticker.image_hash <> ''
  AND pack.status = 1 AND pack.is_official
ORDER BY sticker.avatar_pool_slot;
