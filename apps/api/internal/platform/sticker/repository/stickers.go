package repository

import (
	"context"
	"uuid"

	"kun-galgame-sticker-api/internal/platform/sticker/repository/db"
)

// StickersByID backs the cover lookup for a page of packs: one query for the
// whole page instead of one per pack.
func (r *Repository) StickersByID(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]db.Sticker, error) {
	out := make(map[uuid.UUID]db.Sticker, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.ListStickersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ID] = row
	}
	return out, nil
}

// StickersByPack loads the stickers of several packs in one query, each pack's
// in display order.
func (r *Repository) StickersByPack(ctx context.Context, packIDs ...uuid.UUID) (map[uuid.UUID][]db.Sticker, error) {
	out := make(map[uuid.UUID][]db.Sticker, len(packIDs))
	if len(packIDs) == 0 {
		return out, nil
	}
	rows, err := r.ListStickersByPacks(ctx, packIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.PackID] = append(out[row.PackID], row)
	}
	return out, nil
}

// AppendSticker allocates the next position under a row lock on the owning
// pack. Without the lock two concurrent uploads both read the same
// max(position) and the second insert dies on sticker_pack_position_idx.
//
// The pack's count and, for its first sticker, its cover change in the same
// transaction.
func (r *Repository) AppendSticker(ctx context.Context, row db.CreateStickerParams, limit int) (db.Sticker, error) {
	var created db.Sticker
	err := r.inTx(ctx, func(q *db.Queries) error {
		if _, err := q.LockPack(ctx, row.PackID); err != nil {
			return err
		}
		occupancy, err := q.GetPackOccupancy(ctx, row.PackID)
		if err != nil {
			return err
		}
		if occupancy.Stickers >= int64(limit) {
			return ErrStickerLimit
		}
		row.Position = occupancy.LastPosition + 1
		if created, err = q.CreateSticker(ctx, row); err != nil {
			return err
		}
		if err := q.SyncPackStickerCount(ctx, row.PackID); err != nil {
			return err
		}
		return q.EnsurePackCover(ctx, row.PackID)
	})
	return created, err
}

// RemoveSticker deletes a sticker and settles what its pack derives from it.
func (r *Repository) RemoveSticker(ctx context.Context, packID, id uuid.UUID) error {
	return r.inTx(ctx, func(q *db.Queries) error {
		if _, err := q.LockPack(ctx, packID); err != nil {
			return err
		}
		deleted, err := q.DeleteSticker(ctx, db.DeleteStickerParams{ID: id, PackID: packID})
		if err != nil {
			return err
		}
		if deleted == 0 {
			return ErrNotFound
		}
		if err := q.SyncPackStickerCount(ctx, packID); err != nil {
			return err
		}
		return q.EnsurePackCover(ctx, packID)
	})
}

// ReorderStickers rewrites positions to match the given order, which must name
// every sticker in the pack exactly once.
func (r *Repository) ReorderStickers(ctx context.Context, packID uuid.UUID, ids []uuid.UUID) error {
	return r.inTx(ctx, func(q *db.Queries) error {
		if _, err := q.LockPack(ctx, packID); err != nil {
			return err
		}
		existing, err := q.ListPackStickerIDs(ctx, packID)
		if err != nil {
			return err
		}
		if !sameMembers(existing, ids) {
			return ErrReorderMismatch
		}
		if err := q.VacatePositions(ctx, packID); err != nil {
			return err
		}
		return q.AssignPositions(ctx, db.AssignPositionsParams{Ids: ids, PackID: packID})
	})
}
