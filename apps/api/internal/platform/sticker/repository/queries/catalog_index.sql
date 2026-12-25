-- The queries here answer by catalog id: which characters and games this site
-- holds, and what it holds of each. They back the public face and the search
-- palette, and they are unconditionally scoped to published packs, because
-- there is no viewer to widen them. The join is what does it: sticker rows
-- themselves carry no visibility of their own.
--
-- min() picks an arbitrary row's snapshot per identity, which is fine: every
-- row for one catalog id was written from the same catalog identity.

-- name: CountCharacters :one
SELECT count(DISTINCT s.catalog_character_id) FROM sticker s
JOIN pack ON pack.id = s.pack_id AND pack.status = 1
WHERE s.catalog_character_id IS NOT NULL
  AND (sqlc.narg('search_pattern')::text IS NULL
       OR s.catalog_character_name::text ILIKE sqlc.narg('search_pattern'))
  AND (sqlc.narg('work')::bigint IS NULL OR s.catalog_work_id = sqlc.narg('work'));

-- ListCharacters matches on the whole multilingual document, so a query in any
-- language finds the character. A work id of 0 means the stickers name no game.

-- name: ListCharacters :many
SELECT
  s.catalog_character_id::bigint                AS character_id,
  min(s.catalog_character_name::text)::jsonb    AS character_name,
  min(s.catalog_character_image)::text          AS character_image,
  coalesce(min(s.catalog_work_id), 0)::bigint   AS work_id,
  min(s.catalog_work_name::text)::jsonb         AS work_name,
  count(*)                                      AS sticker_count
FROM sticker s
JOIN pack ON pack.id = s.pack_id AND pack.status = 1
WHERE s.catalog_character_id IS NOT NULL
  AND (sqlc.narg('character')::bigint IS NULL OR s.catalog_character_id = sqlc.narg('character'))
  AND (sqlc.narg('search_pattern')::text IS NULL
       OR s.catalog_character_name::text ILIKE sqlc.narg('search_pattern'))
  AND (sqlc.narg('work')::bigint IS NULL OR s.catalog_work_id = sqlc.narg('work'))
GROUP BY s.catalog_character_id
ORDER BY count(*) DESC, s.catalog_character_id
LIMIT @row_limit::integer OFFSET @row_offset::integer;

-- name: CountWorks :one
SELECT count(DISTINCT s.catalog_work_id) FROM sticker s
JOIN pack ON pack.id = s.pack_id AND pack.status = 1
WHERE s.catalog_work_id IS NOT NULL
  AND (sqlc.narg('search_pattern')::text IS NULL
       OR s.catalog_work_name::text ILIKE sqlc.narg('search_pattern'));

-- ListWorks counts stickers only: how many packs a game is "in" is answered by
-- /works/{id}/packs, and having the number in two places invites the two to
-- disagree -- a pack can declare a game at pack level while none of its
-- stickers name it, and vice versa.

-- name: ListWorks :many
SELECT
  s.catalog_work_id::bigint                AS work_id,
  min(s.catalog_work_name::text)::jsonb    AS work_name,
  min(s.catalog_work_rating)::text         AS work_rating,
  min(pack.catalog_work_cover)::text       AS work_cover,
  count(*)                                 AS sticker_count
FROM sticker s
JOIN pack ON pack.id = s.pack_id AND pack.status = 1
WHERE s.catalog_work_id IS NOT NULL
  AND (sqlc.narg('search_pattern')::text IS NULL
       OR s.catalog_work_name::text ILIKE sqlc.narg('search_pattern'))
GROUP BY s.catalog_work_id
ORDER BY count(*) DESC, s.catalog_work_id
LIMIT @row_limit::integer OFFSET @row_offset::integer;

-- name: CountPublishedStickersByCharacter :one
SELECT count(*) FROM sticker s
JOIN pack ON pack.id = s.pack_id AND pack.status = 1
WHERE s.catalog_character_id = @character_id::bigint;

-- name: ListPublishedStickersByCharacter :many
SELECT s.* FROM sticker s
JOIN pack ON pack.id = s.pack_id AND pack.status = 1
WHERE s.catalog_character_id = @character_id::bigint
ORDER BY s.created_at DESC, s.id DESC
LIMIT @row_limit::integer OFFSET @row_offset::integer;
