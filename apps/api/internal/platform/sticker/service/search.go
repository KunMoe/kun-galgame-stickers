package service

import (
	"context"
	"strings"

	"kun-galgame-sticker-api/internal/platform/sticker/dto"
	"kun-galgame-sticker-api/internal/platform/sticker/model"
	"kun-galgame-sticker-api/internal/platform/sticker/repository"
	"kun-galgame-sticker-api/internal/platform/sticker/repository/db"
	"kun-galgame-sticker-api/pkg/errors"
)

// searchLimit is per lane, not overall: the palette shows two short lists and
// a "see all" that leads to the full discovery page.
const searchLimit = 6

// QuickSearch backs the command palette. It answers from this site's own data
// -- packs and the characters those packs are tagged with -- rather than from
// catalog, because every hit has to lead to a page that exists here. A catalog
// character with no stickers on this site would be a dead end dressed up as a
// result.
func (s *Service) QuickSearch(ctx context.Context, query string) (*dto.SearchResults, *errors.AppError) {
	query = strings.TrimSpace(query)
	out := &dto.SearchResults{
		Packs:      []dto.Pack{},
		Characters: []dto.CatalogCharacter{},
	}
	if query == "" {
		return out, nil
	}

	pattern := repository.Contains(query)
	rows, err := s.repo.ListPacks(ctx, db.ListPacksParams{
		Statuses:      []int16{model.PackPublished},
		SearchPattern: pattern,
		Sort:          dto.SortHot,
		RowLimit:      searchLimit,
	})
	if err != nil {
		return nil, errors.ErrInternal("failed to search packs")
	}
	packs, appErr := s.hydrate(ctx, rows)
	if appErr != nil {
		return nil, appErr
	}
	out.Packs = packs

	hits, err := s.repo.ListCharacters(ctx, db.ListCharactersParams{
		SearchPattern: pattern, RowLimit: searchLimit,
	})
	if err != nil {
		return nil, errors.ErrInternal("failed to search characters")
	}
	for _, hit := range hits {
		out.Characters = append(out.Characters, dto.CatalogCharacter{
			ID:           hit.CharacterID,
			Name:         hit.CharacterName.NonEmpty(),
			ImageURL:     hit.CharacterImage,
			WorkName:     hit.WorkName.NonEmpty(),
			StickerCount: int(hit.StickerCount),
		})
	}
	return out, nil
}
