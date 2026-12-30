-- Not a migration yet. sqlc reads it after the migrations, so the generated
-- queries stop naming sticker.avatar_pool_slot while the column still exists.
-- They name every column, and migrations run before the new API starts: one
-- that dropped the column first would break the API that is still running.
--
-- It becomes migration 000011 once an API built from this is live.

DROP INDEX sticker_avatar_pool_slot_idx;
ALTER TABLE sticker DROP COLUMN avatar_pool_slot;
