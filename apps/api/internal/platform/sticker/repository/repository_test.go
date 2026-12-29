package repository_test

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"uuid"

	"kun-galgame-sticker-api/internal/platform/sticker/dto"
	"kun-galgame-sticker-api/internal/platform/sticker/model"
	"kun-galgame-sticker-api/internal/platform/sticker/repository"
	"kun-galgame-sticker-api/internal/platform/sticker/repository/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

// These tests need a throwaway database with the migrations applied:
//
//	createdb kungalgame_sticker_test
//	KUN_DATABASE_URL=<test dsn> go run ./cmd/migrate -dir up
//	STICKER_TEST_DSN=<test dsn> go test ./internal/platform/sticker/repository/
//
// Without STICKER_TEST_DSN they skip, so `go test ./...` stays green on a
// machine with no database. CI sets KUN_REQUIRE_TEST_DB, because there a skip
// would be a green job that tested nothing.
func testRepo(t *testing.T) *repository.Repository {
	t.Helper()
	dsn := os.Getenv("STICKER_TEST_DSN")
	if dsn == "" {
		if os.Getenv("KUN_REQUIRE_TEST_DB") != "" {
			t.Fatal("KUN_REQUIRE_TEST_DB is set but STICKER_TEST_DSN is not")
		}
		t.Skip("set STICKER_TEST_DSN to run repository tests")
	}
	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return repository.New(pool)
}

const testOwner = 4242

func newPack(t *testing.T, repo *repository.Repository, title string) db.Pack {
	t.Helper()
	pack, err := repo.CreatePack(t.Context(), db.CreatePackParams{
		OwnerUID:        testOwner,
		Title:           model.MultilingualText{"zh-cn": title},
		Description:     model.MultilingualText{},
		SearchText:      title,
		CatalogWorkName: model.MultilingualText{},
	})
	if err != nil {
		t.Fatalf("create pack: %v", err)
	}
	// The test's own context is cancelled before cleanups run.
	t.Cleanup(func() { _ = repo.RemovePack(context.Background(), pack.ID) })
	return pack
}

func reload(t *testing.T, repo *repository.Repository, id uuid.UUID) db.Pack {
	t.Helper()
	pack, err := repo.GetPack(t.Context(), id)
	if err != nil {
		t.Fatalf("reload pack: %v", err)
	}
	return pack
}

func sticker(packID uuid.UUID) db.CreateStickerParams {
	empty := model.MultilingualText{}
	return db.CreateStickerParams{
		PackID: packID, ImageHash: strings.Repeat("a", 64),
		Game: empty, CharacterName: empty, CatalogWorkName: empty, CatalogCharacterName: empty,
	}
}

func appendStickers(t *testing.T, repo *repository.Repository, packID uuid.UUID, n int) []uuid.UUID {
	t.Helper()
	ids := make([]uuid.UUID, 0, n)
	for range n {
		row, err := repo.AppendSticker(t.Context(), sticker(packID), 100)
		if err != nil {
			t.Fatalf("append: %v", err)
		}
		ids = append(ids, row.ID)
	}
	return ids
}

func order(t *testing.T, repo *repository.Repository, packID uuid.UUID) []uuid.UUID {
	t.Helper()
	byPack, err := repo.StickersByPack(t.Context(), packID)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	ids := make([]uuid.UUID, 0, len(byPack[packID]))
	for i, row := range byPack[packID] {
		if row.Position != i+1 {
			t.Fatalf("position %d at index %d, want %d", row.Position, i, i+1)
		}
		ids = append(ids, row.ID)
	}
	return ids
}

func TestAppendIsSafeUnderConcurrency(t *testing.T) {
	repo := testRepo(t)
	pack := newPack(t, repo, "test")

	const workers = 12
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for range workers {
		wg.Go(func() {
			if _, err := repo.AppendSticker(t.Context(), sticker(pack.ID), 100); err != nil {
				errs <- err
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent append: %v", err)
	}

	stored := order(t, repo, pack.ID)
	if len(stored) != workers {
		t.Fatalf("stored %d stickers, want %d", len(stored), workers)
	}
	fresh := reload(t, repo, pack.ID)
	if fresh.StickerCount != workers {
		t.Errorf("sticker_count = %d, want %d", fresh.StickerCount, workers)
	}
	if fresh.CoverStickerID == nil || *fresh.CoverStickerID != stored[0] {
		t.Errorf("cover = %v, want the first sticker %s", fresh.CoverStickerID, stored[0])
	}
}

func TestAppendRefusesPastTheLimit(t *testing.T) {
	repo := testRepo(t)
	pack := newPack(t, repo, "test")
	appendStickers(t, repo, pack.ID, 3)

	if _, err := repo.AppendSticker(t.Context(), sticker(pack.ID), 3); !errors.Is(err, repository.ErrStickerLimit) {
		t.Fatalf("append past the limit returned %v, want the limit error", err)
	}
}

func TestReorder(t *testing.T) {
	repo := testRepo(t)
	pack := newPack(t, repo, "test")
	ids := appendStickers(t, repo, pack.ID, 3)

	reversed := []uuid.UUID{ids[2], ids[1], ids[0]}
	if err := repo.ReorderStickers(t.Context(), pack.ID, reversed); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	if got := order(t, repo, pack.ID); !slices.Equal(got, reversed) {
		t.Fatalf("order = %v, want %v", got, reversed)
	}

	for name, bad := range map[string][]uuid.UUID{
		"short":     ids[:2],
		"foreign":   {ids[0], ids[1], uuid.New()},
		"duplicate": {ids[0], ids[1], ids[1]},
	} {
		if err := repo.ReorderStickers(t.Context(), pack.ID, bad); !errors.Is(err, repository.ErrReorderMismatch) {
			t.Errorf("%s list returned %v, want a mismatch error", name, err)
		}
	}
}

// Deleting the cover used to save the pack as it was read before the delete,
// which put the old sticker_count back.
func TestRemovingTheCoverPromotesTheNextSticker(t *testing.T) {
	repo := testRepo(t)
	pack := newPack(t, repo, "test")
	ids := appendStickers(t, repo, pack.ID, 2)

	if err := repo.RemoveSticker(t.Context(), pack.ID, ids[0]); err != nil {
		t.Fatalf("remove: %v", err)
	}
	fresh := reload(t, repo, pack.ID)
	if fresh.StickerCount != 1 || fresh.CoverStickerID == nil || *fresh.CoverStickerID != ids[1] {
		t.Fatalf("count %d cover %v, want 1 and %s", fresh.StickerCount, fresh.CoverStickerID, ids[1])
	}

	if err := repo.RemoveSticker(t.Context(), pack.ID, ids[1]); err != nil {
		t.Fatalf("remove last: %v", err)
	}
	if fresh = reload(t, repo, pack.ID); fresh.StickerCount != 0 || fresh.CoverStickerID != nil {
		t.Fatalf("count %d cover %v, want an empty coverless pack", fresh.StickerCount, fresh.CoverStickerID)
	}
	if err := repo.RemoveSticker(t.Context(), pack.ID, ids[1]); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("removing it twice returned %v, want not found", err)
	}
}

func TestSetPackTags(t *testing.T) {
	repo := testRepo(t)
	pack := newPack(t, repo, "test")
	appendStickers(t, repo, pack.ID, 1)
	if err := repo.PublishPack(t.Context(), pack.ID); err != nil {
		t.Fatalf("publish: %v", err)
	}

	slugs := func() []string {
		byPack, err := repo.TagsByPack(t.Context(), []uuid.UUID{pack.ID})
		if err != nil {
			t.Fatalf("tags: %v", err)
		}
		out := []string{}
		for _, tag := range byPack[pack.ID] {
			if tag.PackCount != 1 {
				t.Errorf("%s: pack_count = %d, want 1", tag.Slug, tag.PackCount)
			}
			out = append(out, tag.Slug)
		}
		return out
	}

	if err := repo.SetPackTags(t.Context(), pack.ID, []string{"Rw Test B", "rw test a", "RW test b", "!!!"}); err != nil {
		t.Fatalf("set tags: %v", err)
	}
	if got := slugs(); !slices.Equal(got, []string{"rw-test-a", "rw-test-b"}) {
		t.Fatalf("tags = %v", got)
	}
	if err := repo.SetPackTags(t.Context(), pack.ID, []string{"rw test a"}); err != nil {
		t.Fatalf("replace tags: %v", err)
	}
	if got := slugs(); !slices.Equal(got, []string{"rw-test-a"}) {
		t.Fatalf("tags after replacing = %v", got)
	}
	if err := repo.SetPackTags(t.Context(), pack.ID, nil); err != nil {
		t.Fatalf("clear tags: %v", err)
	}
	if got := slugs(); len(got) != 0 {
		t.Fatalf("tags after clearing = %v", got)
	}
}

// ListPacks picks its order at run time, and CountPacks repeats its filter.
func TestListPacksSortsAndCounts(t *testing.T) {
	repo := testRepo(t)
	a, b := newPack(t, repo, "rwlist 100% a"), newPack(t, repo, "rwlist 100x b")
	for range 2 {
		if err := repo.BumpPackDownload(t.Context(), a.ID); err != nil {
			t.Fatalf("bump: %v", err)
		}
	}
	for _, pack := range []db.Pack{a, b} {
		if err := repo.PublishPack(t.Context(), pack.ID); err != nil {
			t.Fatalf("publish: %v", err)
		}
	}
	if err := repo.SetPackSearchText(t.Context(), db.SetPackSearchTextParams{ID: a.ID, SearchText: a.SearchText}); err != nil {
		t.Fatalf("touch: %v", err)
	}

	list := func(search, sort string) []uuid.UUID {
		filter := db.CountPacksParams{
			Statuses: []int16{model.PackPublished}, OwnerUID: repository.OrNull(testOwner),
			SearchPattern: repository.Contains(search),
		}
		total, err := repo.CountPacks(t.Context(), filter)
		if err != nil {
			t.Fatalf("count: %v", err)
		}
		rows, err := repo.ListPacks(t.Context(), db.ListPacksParams{
			Statuses: filter.Statuses, OwnerUID: filter.OwnerUID, SearchPattern: filter.SearchPattern,
			Sort: sort, RowLimit: 50,
		})
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		if int(total) != len(rows) {
			t.Errorf("%q: counted %d, listed %d", search, total, len(rows))
		}
		ids := []uuid.UUID{}
		for _, row := range rows {
			ids = append(ids, row.ID)
		}
		return ids
	}

	for sort, want := range map[string][]uuid.UUID{
		dto.SortNew:     {b.ID, a.ID},
		dto.SortHot:     {a.ID, b.ID},
		dto.SortUpdated: {a.ID, b.ID},
	} {
		if got := list("rwlist", sort); !slices.Equal(got, want) {
			t.Errorf("sort %s = %v, want %v", sort, got, want)
		}
	}
	if got := list("100%", dto.SortNew); !slices.Equal(got, []uuid.UUID{a.ID}) {
		t.Errorf("a literal %% matched %v, want only %s", got, a.ID)
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Cat Girl":    "cat-girl",
		"  cat girl ": "cat-girl",
		"猫娘":          "猫娘",
		"日常 / 吐槽":     "日常-吐槽",
		"!!!":         "",
		"a---b":       "a-b",
	}
	for in, want := range cases {
		if got := repository.Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

// Consumers pick with hash(name) % length, so another length gives every
// account without an avatar a different picture.
func TestAvatarPoolHas64Slots(t *testing.T) {
	repo := testRepo(t)
	pool, err := repo.ListAvatarPoolHashes(t.Context())
	if err != nil {
		t.Fatalf("list pool: %v", err)
	}
	if len(pool) != 64 {
		t.Fatalf("pool has %d slots, want 64", len(pool))
	}

	// The image service deletes a picture nobody has pinged for a year.
	pinged, err := repo.ListImageHashes(t.Context())
	if err != nil {
		t.Fatalf("list image hashes: %v", err)
	}
	for _, hash := range pool {
		if !slices.Contains(pinged, hash) {
			t.Errorf("pool picture %s is not pinged", hash)
		}
	}
}
