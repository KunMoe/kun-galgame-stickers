-- name: GetPack :one
SELECT * FROM pack WHERE id = $1;

-- name: ListPacksByIDs :many
SELECT * FROM pack WHERE id = ANY(@ids::uuid[]);

-- CountPacks and ListPacks must keep the same WHERE clause: total is what
-- decides whether another page exists. An unset filter is NULL (or false), and
-- the planner folds it away before choosing an index.

-- name: CountPacks :one
SELECT count(*) FROM pack
WHERE status = ANY(@statuses::smallint[])
  AND (sqlc.narg('owner_uid')::integer IS NULL OR owner_uid = sqlc.narg('owner_uid'))
  AND (NOT @official_only::boolean OR is_official)
  AND (sqlc.narg('content_rating')::smallint IS NULL OR content_rating = sqlc.narg('content_rating'))
  AND (sqlc.narg('search_pattern')::text IS NULL OR search_text ILIKE sqlc.narg('search_pattern'))
  AND (NOT @linked_only::boolean OR catalog_work_id IS NOT NULL)
  AND (sqlc.narg('declared_work')::bigint IS NULL OR catalog_work_id = sqlc.narg('declared_work'))
  AND (
    sqlc.narg('any_work')::bigint IS NULL
    OR catalog_work_id = sqlc.narg('any_work')
    OR EXISTS (
      SELECT 1 FROM sticker s
      WHERE s.pack_id = pack.id AND s.catalog_work_id = sqlc.narg('any_work')
    )
  )
  AND (
    sqlc.narg('tag_slug')::text IS NULL
    OR EXISTS (
      SELECT 1 FROM pack_tag pt JOIN tag t ON t.id = pt.tag_id
      WHERE pt.pack_id = pack.id AND t.slug = sqlc.narg('tag_slug')
    )
  );

-- Every order ends with id: uuidv7 is monotonic, so it is a stable tiebreaker.
-- Without one, the seven official packs share a published_at and paging through
-- ties can repeat or skip rows.

-- name: ListPacks :many
SELECT * FROM pack
WHERE status = ANY(@statuses::smallint[])
  AND (sqlc.narg('owner_uid')::integer IS NULL OR owner_uid = sqlc.narg('owner_uid'))
  AND (NOT @official_only::boolean OR is_official)
  AND (sqlc.narg('content_rating')::smallint IS NULL OR content_rating = sqlc.narg('content_rating'))
  AND (sqlc.narg('search_pattern')::text IS NULL OR search_text ILIKE sqlc.narg('search_pattern'))
  AND (NOT @linked_only::boolean OR catalog_work_id IS NOT NULL)
  AND (sqlc.narg('declared_work')::bigint IS NULL OR catalog_work_id = sqlc.narg('declared_work'))
  AND (
    sqlc.narg('any_work')::bigint IS NULL
    OR catalog_work_id = sqlc.narg('any_work')
    OR EXISTS (
      SELECT 1 FROM sticker s
      WHERE s.pack_id = pack.id AND s.catalog_work_id = sqlc.narg('any_work')
    )
  )
  AND (
    sqlc.narg('tag_slug')::text IS NULL
    OR EXISTS (
      SELECT 1 FROM pack_tag pt JOIN tag t ON t.id = pt.tag_id
      WHERE pt.pack_id = pack.id AND t.slug = sqlc.narg('tag_slug')
    )
  )
ORDER BY
  CASE WHEN @sort::text = 'hot' THEN download_count END DESC,
  CASE WHEN @sort::text = 'hot' THEN view_count END DESC,
  CASE WHEN @sort::text = 'updated' THEN updated_at END DESC,
  CASE WHEN @sort::text <> 'updated' THEN published_at END DESC NULLS LAST,
  CASE WHEN @sort::text = 'new' THEN created_at END DESC,
  id DESC
LIMIT @row_limit::integer OFFSET @row_offset::integer;

-- ListOfficialPacks is the picker's pack list, in creation order, so it
-- deliberately ignores the list filters: an editor panel in someone else's app
-- shows the same tabs to everyone.

-- name: ListOfficialPacks :many
SELECT * FROM pack
WHERE status = 1 AND is_official
ORDER BY created_at, id;

-- name: CountPacksByOwner :one
SELECT count(*) FROM pack WHERE owner_uid = $1;

-- name: CreatePack :one
INSERT INTO pack (
  owner_uid, content_rating, title, description, search_text,
  catalog_work_id, catalog_work_name, catalog_work_cover, catalog_work_rating
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- Writes name the columns they own. A whole-row save would put back whatever
-- the counters and sticker_count were when the row was read.

-- name: UpdatePackDetails :exec
UPDATE pack SET
  content_rating      = $2,
  title               = $3,
  description         = $4,
  cover_sticker_id    = $5,
  search_text         = $6,
  catalog_work_id     = $7,
  catalog_work_name   = $8,
  catalog_work_cover  = $9,
  catalog_work_rating = $10,
  updated_at          = now()
WHERE id = $1;

-- name: PublishPack :exec
UPDATE pack SET
  status       = 1,
  published_at = coalesce(published_at, now()),
  updated_at   = now()
WHERE id = $1;

-- name: HidePack :exec
UPDATE pack SET status = 2, updated_at = now() WHERE id = $1;

-- name: SetPackSearchText :exec
UPDATE pack SET search_text = $2, updated_at = now() WHERE id = $1;

-- EnsurePackCover gives a coverless pack its first sticker as the cover. It
-- runs after an insert (the first sticker of a pack) and after a delete, where
-- the foreign key has already cleared a cover that pointed at the deleted row.

-- name: EnsurePackCover :exec
UPDATE pack SET
  cover_sticker_id = (
    SELECT s.id FROM sticker s WHERE s.pack_id = pack.id ORDER BY s.position LIMIT 1
  ),
  updated_at = now()
WHERE pack.id = $1 AND pack.cover_sticker_id IS NULL;

-- SyncPackStickerCount recomputes rather than increments: a recount from the
-- same transaction as the change cannot drift.

-- name: SyncPackStickerCount :exec
UPDATE pack SET
  sticker_count = (SELECT count(*) FROM sticker s WHERE s.pack_id = pack.id)
WHERE pack.id = $1;

-- name: BumpPackDownload :exec
UPDATE pack SET download_count = download_count + 1 WHERE id = $1;

-- name: BumpPackView :exec
UPDATE pack SET view_count = view_count + 1 WHERE id = $1;

-- name: LockPack :one
SELECT id FROM pack WHERE id = $1 FOR UPDATE;

-- name: DeletePack :exec
DELETE FROM pack WHERE id = $1;
