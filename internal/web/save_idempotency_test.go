package web

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"vaultedit/internal/core"
	"vaultedit/internal/drive"
)

func TestSaveOnceDeduplicatesInFlightAndCompleted(t *testing.T) {
	api := &apiServer{}
	req := saveRequest{ClientMutationID: "mutation-123", ParentID: "folder", Name: "new.md", Content: "hello"}
	var calls atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	execute := func() (drive.SaveResult, error) {
		if calls.Add(1) == 1 {
			close(entered)
		}
		<-release
		return drive.SaveResult{File: core.FileMeta{ID: "created-1", Name: "new.md"}, Created: true}, nil
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, conflict, err := api.saveOnce(context.Background(), req, execute)
			if err != nil || conflict || got.File.ID != "created-1" {
				t.Errorf("got %v conflict=%v err=%v", got, conflict, err)
			}
		}()
	}
	<-entered
	close(release)
	wg.Wait()
	if got := calls.Load(); got != 1 {
		t.Fatalf("Drive executed %d times, want 1", got)
	}
	_, _, _ = api.saveOnce(context.Background(), req, execute)
	if got := calls.Load(); got != 1 {
		t.Fatalf("completed request replay executed %d times", got)
	}
	altered := req
	altered.Content = "different"
	_, conflict, _ := api.saveOnce(context.Background(), altered, execute)
	if !conflict {
		t.Fatal("same mutation ID with different content must conflict")
	}
}

func TestSaveOnceRetriesFailedWrite(t *testing.T) {
	api := &apiServer{}
	req := saveRequest{ClientMutationID: "retry-123", Name: "retry.md"}
	count := 0
	execute := func() (drive.SaveResult, error) {
		count++
		if count == 1 {
			return drive.SaveResult{}, errors.New("transient error")
		}
		return drive.SaveResult{File: core.FileMeta{ID: "second"}}, nil
	}
	_, _, err := api.saveOnce(context.Background(), req, execute)
	if err == nil {
		t.Fatal("expected first error")
	}
	got, conflict, err := api.saveOnce(context.Background(), req, execute)
	if err != nil || conflict || got.File.ID != "second" || count != 2 {
		t.Fatalf("retry: %+v %v %v count=%d", got, conflict, err, count)
	}
}
