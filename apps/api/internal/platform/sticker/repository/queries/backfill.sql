-- Used by cmd/catalog-backfill only. A NULL pack_limit is LIMIT NULL: no limit.

-- name: ListStickersToLink :many
SELECT * FROM sticker
WHERE game <> '{}'
  AND (@refresh::boolean OR catalog_work_id IS NULL)
  AND pack_id IN (
    SELECT p.id FROM pack p ORDER BY p.created_at LIMIT sqlc.narg('pack_limit')::integer
  )
ORDER BY pack_id, position;

-- name: LinkSticker :exec
UPDATE sticker SET
  catalog_work_id         = $2,
  catalog_work_name       = $3,
  catalog_work_rating     = $4,
  catalog_character_id    = $5,
  catalog_character_name  = $6,
  catalog_character_image = $7,
  updated_at              = now()
WHERE id = $1;

-- name: RebuildPackSearchText :exec
UPDATE pack SET search_text = btrim(
  coalesce((SELECT string_agg(t.value, ' ') FROM jsonb_each_text(pack.title) AS t), '') || ' ' ||
  coalesce((SELECT string_agg(d.value, ' ') FROM jsonb_each_text(pack.description) AS d), '') || ' ' ||
  coalesce((SELECT string_agg(w.value, ' ') FROM jsonb_each_text(pack.catalog_work_name) AS w), '') || ' ' ||
  coalesce((SELECT string_agg(DISTINCT sw.value, ' ')
            FROM sticker s, jsonb_each_text(s.catalog_work_name) AS sw
            WHERE s.pack_id = pack.id), '')
)
WHERE pack.id = $1;
