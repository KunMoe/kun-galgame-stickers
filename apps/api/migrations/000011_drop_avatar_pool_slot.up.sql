-- The default avatars have lived in avatar_pool since 000010, and the API that
-- was running when this was written no longer names this column.
--
-- The 64 slot numbers are not copied anywhere: on 2026-12-29 production still
-- held exactly what 000008 seeded, and down puts that back.

DROP INDEX sticker_avatar_pool_slot_idx;
ALTER TABLE sticker DROP COLUMN avatar_pool_slot;
