package runtime

import (
	"context"
	"testing"
	"time"

	"vaultedit/internal/core"
	"vaultedit/internal/diary"
	"vaultedit/internal/drive"
)

func TestDiaryCacheUpsertsOnlyKnownParents(t *testing.T) {
	a := &App{}
	a.SetDiaryListCache([]diary.Entry{{File: core.FileMeta{ID: "old", Name: "2026-11-17.md"}, ParentID: "month", Date: "2026-11-17"}})
	a.UpsertDiaryListCache(core.FileMeta{ID: "other", Name: "2026-11-18.md"}, "unrelated", false)
	list, _ := a.DiaryListCache()
	if len(list) != 1 {
		t.Fatalf("unexpected unrelated insert %+v", list)
	}
	a.UpsertDiaryListCache(core.FileMeta{ID: "today", Name: "2026-11-18.md"}, "month", false)
	list, _ = a.DiaryListCache()
	if len(list) != 2 || list[0].File.ID != "today" || !list[0].DayBoundary {
		t.Fatalf("upsert failed %+v", list)
	}
	a.UpsertDiaryListCache(core.FileMeta{ID: "today", Name: "2026-11-18 (1).md"}, "month", false)
	list, _ = a.DiaryListCache()
	if len(list) != 2 || list[0].File.Name != "2026-11-18 (1).md" {
		t.Fatalf("update failed %+v", list)
	}
	a.InvalidateDiaryListCache()
	if _, ready := a.DiaryListCache(); ready {
		t.Fatal("cache should be invalidated")
	}
}

type blockingListDrive struct {
	drive.Client
	entered chan struct{}
	release chan struct{}
}

func (d *blockingListDrive) ListChildren(ctx context.Context, parent string) ([]core.FileMeta, error) {
	select {
	case d.entered <- struct{}{}:
	default:
	}
	select {
	case <-d.release:
		return []core.FileMeta{}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
func TestDiaryCacheBackgroundRefreshCannotOverwriteNewSave(t *testing.T) {
	a := &App{}
	a.SetDiaryListCache([]diary.Entry{{File: core.FileMeta{ID: "old", Name: "2026-11-17.md"}, ParentID: "month", Date: "2026-11-17"}})
	a.mu.Lock()
	a.diaryListUpdatedAt = time.Now().Add(-time.Minute)
	a.mu.Unlock()
	d := &blockingListDrive{entered: make(chan struct{}, 1), release: make(chan struct{})}
	a.RefreshDiaryListCacheAsync(d, "root", diary.Settings{RootFolder: "."})
	select {
	case <-d.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("refresh never started")
	}
	a.UpsertDiaryListCache(core.FileMeta{ID: "new", Name: "2026-11-18.md"}, "month", false)
	close(d.release)
	deadline := time.Now().Add(2 * time.Second)
	for {
		a.mu.RLock()
		busy := a.diaryListRefreshing
		a.mu.RUnlock()
		if !busy {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("refresh did not finish")
		}
		time.Sleep(time.Millisecond * 5)
	}
	list, ready := a.DiaryListCache()
	if !ready || len(list) != 2 || list[0].File.ID != "new" {
		t.Fatalf("stale refresh overwrote save %+v", list)
	}
}
