package repository

import (
	"context"
	"strings"
	"unicode"
	"uuid"

	"kun-galgame-sticker-api/internal/platform/sticker/model"
	"kun-galgame-sticker-api/internal/platform/sticker/repository/db"
)

// TagsByPack loads the tags of a whole page of packs in one query.
func (r *Repository) TagsByPack(ctx context.Context, packIDs []uuid.UUID) (map[uuid.UUID][]db.Tag, error) {
	out := make(map[uuid.UUID][]db.Tag, len(packIDs))
	if len(packIDs) == 0 {
		return out, nil
	}
	rows, err := r.ListTagsByPacks(ctx, packIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.PackID] = append(out[row.PackID], row.Tag)
	}
	return out, nil
}

// SetPackTags replaces a pack's tags, creating any label that does not exist
// yet. Labels are free text from the author; the slug is what deduplicates
// them, so "Cat Girl" and "cat girl" land on one tag.
func (r *Repository) SetPackTags(ctx context.Context, packID uuid.UUID, labels []string) error {
	return r.inTx(ctx, func(q *db.Queries) error {
		previous, err := q.ListPackTagIDs(ctx, packID)
		if err != nil {
			return err
		}

		tagIDs := make([]uuid.UUID, 0, len(labels))
		seen := map[string]bool{}
		for _, label := range labels {
			slug := Slugify(label)
			if slug == "" || seen[slug] {
				continue
			}
			seen[slug] = true
			id, err := q.UpsertTag(ctx, db.UpsertTagParams{
				Slug: slug,
				Name: model.MultilingualText{"und": strings.TrimSpace(label)},
			})
			if err != nil {
				return err
			}
			tagIDs = append(tagIDs, id)
		}

		if err := q.ClearPackTags(ctx, packID); err != nil {
			return err
		}
		if err := q.AddPackTags(ctx, db.AddPackTagsParams{PackID: packID, TagIds: tagIDs}); err != nil {
			return err
		}
		return q.RecountTags(ctx, append(previous, tagIDs...))
	})
}

// RecountPackTags refreshes the counters of every tag on a pack.
func (r *Repository) RecountPackTags(ctx context.Context, packID uuid.UUID) error {
	ids, err := r.ListPackTagIDs(ctx, packID)
	if err != nil {
		return err
	}
	return r.RecountTags(ctx, ids)
}

// RemovePack deletes a pack. Its stickers and pack_tag rows go with it (ON
// DELETE CASCADE), which is why the tags to recount are read first.
func (r *Repository) RemovePack(ctx context.Context, id uuid.UUID) error {
	return r.inTx(ctx, func(q *db.Queries) error {
		tagIDs, err := q.ListPackTagIDs(ctx, id)
		if err != nil {
			return err
		}
		if err := q.DeletePack(ctx, id); err != nil {
			return err
		}
		return q.RecountTags(ctx, tagIDs)
	})
}

// Slugify keeps CJK as-is -- a Chinese tag has no ASCII transliteration worth
// guessing -- and collapses everything that is not a letter or digit into "-".
func Slugify(label string) string {
	var b strings.Builder
	lastDash := true
	for _, r := range strings.ToLower(strings.TrimSpace(label)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			lastDash = false
		case !lastDash:
			b.WriteRune('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
