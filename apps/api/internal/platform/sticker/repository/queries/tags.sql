-- ListPopularTags pages the tags in use, most used first. The slug tiebreaker
-- keeps the order total, so paging by offset neither repeats nor skips a tag.

-- name: ListPopularTags :many
SELECT * FROM tag
WHERE pack_count > 0
ORDER BY pack_count DESC, slug
LIMIT @row_limit::integer OFFSET @row_offset::integer;

-- name: CountPopularTags :one
SELECT count(*) FROM tag WHERE pack_count > 0;

-- name: ListTagsByPacks :many
SELECT pack_tag.pack_id, sqlc.embed(tag) FROM pack_tag
JOIN tag ON tag.id = pack_tag.tag_id
WHERE pack_tag.pack_id = ANY(@pack_ids::uuid[])
ORDER BY tag.slug;

-- name: ListPackTagIDs :many
SELECT tag_id FROM pack_tag WHERE pack_id = $1;

-- The no-op update is what makes RETURNING answer for a slug that exists.

-- name: UpsertTag :one
INSERT INTO tag (slug, name) VALUES ($1, $2)
ON CONFLICT (slug) DO UPDATE SET slug = excluded.slug
RETURNING id;

-- name: ClearPackTags :exec
DELETE FROM pack_tag WHERE pack_id = $1;

-- name: AddPackTags :exec
INSERT INTO pack_tag (pack_id, tag_id)
SELECT @pack_id::uuid, unnest(@tag_ids::uuid[]);

-- pack_count only counts published packs, so publishing or hiding a pack
-- changes it as much as retagging one does.

-- name: RecountTags :exec
UPDATE tag SET pack_count = (
  SELECT count(*) FROM pack_tag pt
  JOIN pack p ON p.id = pt.pack_id
  WHERE pt.tag_id = tag.id AND p.status = 1
)
WHERE tag.id = ANY(@ids::uuid[]);
