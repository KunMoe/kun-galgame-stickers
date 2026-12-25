package service

import (
	"net/http"
	"strings"
	"time"
	"uuid"

	"kun-galgame-sticker-api/internal/platform/sticker/dto"
	"kun-galgame-sticker-api/internal/platform/sticker/repository"
	"kun-galgame-sticker-api/internal/platform/sticker/repository/db"
	"kun-galgame-sticker-api/pkg/catalogclient"
	"kun-galgame-sticker-api/pkg/communityclient"
	"kun-galgame-sticker-api/pkg/imageclient"
	"kun-galgame-sticker-api/pkg/perm"
	"kun-galgame-sticker-api/pkg/userclient"
)

const (
	MaxStickersPerPack = 80
	MaxPacksPerUser    = 20
	MaxUploadsPerDay   = 200
	MaxUploadBytes     = 10 << 20
	MaxTagsPerPack     = 10
	MaxTextRunes       = 200

	// characterStickerLimit caps the character page. A popular character can
	// appear in far more stickers than one page should render, and the page
	// leads with the newest.
	characterStickerLimit = 120

	imagePreset  = "sticker"
	thumbVariant = "320"
)

// localeKeys is the multilingual key space the database uses. It is wider than
// the three UI locales on purpose: zh-tw has no UI of its own but the seeded
// official packs carry it.
var localeKeys = map[string]bool{
	"zh-cn": true,
	"zh-tw": true,
	"ja-jp": true,
	"en-us": true,
}

// Viewer is who is asking. Roles come from the OP and decide whether a
// moderator may see something its author has not published.
type Viewer struct {
	UID int
	// Sub is the OP's uuid for this user. The image service records it as the
	// uploader so an image can be traced back to a person, not just to a site.
	Sub   string
	Roles []string
}

func (v Viewer) canSeeUnpublished(p *db.Pack) bool {
	if v.UID > 0 && p.OwnerUID == v.UID {
		return true
	}
	return perm.Can(v.Roles, perm.PackViewHidden)
}

func (v Viewer) canEdit(p *db.Pack) bool {
	if v.UID > 0 && p.OwnerUID == v.UID {
		return true
	}
	return perm.Can(v.Roles, perm.PackEditAny)
}

type Service struct {
	repo      *repository.Repository
	images    *imageclient.Client
	users     *userclient.Client
	catalog   *catalogclient.Client
	community *communityclient.Client
	http      *http.Client
}

func New(
	repo *repository.Repository,
	images *imageclient.Client,
	users *userclient.Client,
	catalog *catalogclient.Client,
	community *communityclient.Client,
) *Service {
	return &Service{
		repo:      repo,
		images:    images,
		users:     users,
		catalog:   catalog,
		community: community,
		http:      &http.Client{Timeout: downloadTimeout},
	}
}

func (s *Service) urls(hash string) (main string, thumb string) {
	if hash == "" || s.images == nil {
		return "", ""
	}
	return s.images.MainURL(hash), s.images.VariantURL(hash, thumbVariant)
}

func (s *Service) stickerDTO(row db.Sticker) dto.Sticker {
	main, thumb := s.urls(row.ImageHash)
	return dto.Sticker{
		ID:            row.ID.String(),
		PackID:        row.PackID.String(),
		Position:      row.Position,
		Width:         row.Width,
		Height:        row.Height,
		Game:          row.Game.NonEmpty(),
		CharacterName: row.CharacterName.NonEmpty(),
		VndbID:        row.VndbID,
		Note:          row.Note,
		ImageURL:      main,
		ThumbURL:      thumb,
		CatalogWork:   workDTO(row.CatalogWorkID, row.CatalogWorkName, "", row.CatalogWorkRating),
		CatalogCharacter: characterDTO(
			row.CatalogCharacterID, row.CatalogCharacterName, row.CatalogCharacterImage,
		),
	}
}

func (s *Service) packDTO(
	row db.Pack,
	cover *db.Sticker,
	tags []db.Tag,
	author userclient.User,
) dto.Pack {
	out := dto.Pack{
		ID:            row.ID.String(),
		Status:        row.Status,
		IsOfficial:    row.IsOfficial,
		ContentRating: row.ContentRating,
		Title:         row.Title.NonEmpty(),
		Description:   row.Description.NonEmpty(),
		StickerCount:  row.StickerCount,
		ViewCount:     row.ViewCount,
		DownloadCount: row.DownloadCount,
		Author:        authorDTO(author),
		Tags:          tagDTOs(tags),
		CreatedAt:     row.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     row.UpdatedAt.UTC().Format(time.RFC3339),
		CatalogWork:   workDTO(row.CatalogWorkID, row.CatalogWorkName, row.CatalogWorkCover, row.CatalogWorkRating),
	}
	if cover != nil {
		out.CoverURL, out.CoverThumbURL = s.urls(cover.ImageHash)
		out.CoverStickerID = cover.ID.String()
	}
	if row.PublishedAt != nil {
		published := row.PublishedAt.UTC().Format(time.RFC3339)
		out.PublishedAt = &published
	}
	return out
}

func authorDTO(u userclient.User) dto.Author {
	return dto.Author{ID: u.ID, Name: u.Name, Avatar: u.Avatar, Cosmetics: u.Cosmetics}
}

func tagDTOs(rows []db.Tag) []dto.Tag {
	out := make([]dto.Tag, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.Tag{
			ID:        row.ID.String(),
			Slug:      row.Slug,
			Name:      row.Name.NonEmpty(),
			PackCount: row.PackCount,
		})
	}
	return out
}

// sanitizeML drops unknown locale keys, trims, and truncates by rune. The old
// implementation sliced by byte, which cut multi-byte characters in half.
func sanitizeML(in dto.MultilingualText) dto.MultilingualText {
	clean := dto.MultilingualText{}
	for key, value := range in {
		key = strings.ToLower(strings.TrimSpace(key))
		if !localeKeys[key] {
			continue
		}
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if runes := []rune(value); len(runes) > MaxTextRunes {
			value = string(runes[:MaxTextRunes])
		}
		clean[key] = value
	}
	return clean
}

// searchText flattens every language of every searchable field into the one
// column the trigram index sits on, so a Japanese query finds a pack whose
// Japanese title matches even when the UI is Chinese. Callers pass the title,
// the description, and the names of the games involved -- a pack made from a
// game should be findable by that game's name even when its own title never
// mentions it.
func searchText(fields ...dto.MultilingualText) string {
	parts := make([]string, 0, 12)
	seen := map[string]bool{}
	for _, field := range fields {
		for _, value := range field {
			if value == "" || seen[value] {
				continue
			}
			seen[value] = true
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, " ")
}

func parseUUID(raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil() {
		return uuid.Nil(), false
	}
	return id, true
}
