package drive

import (
	"context"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"

	"vaultedit/internal/core"
)

const defaultMaxScanWorkers = 8

var (
	// ErrInvalidPageToken is returned when changes.list reports an invalid or expired pageToken.
	ErrInvalidPageToken = errors.New("drive: invalid or expired change page token")

	// ErrChangeFeedUnsupported is returned when the underlying Client does not implement ChangeFeedClient.
	ErrChangeFeedUnsupported = errors.New("drive: client does not implement ChangeFeedClient")
)

// ChangeEvent represents a single item returned by Google Drive's changes.list API.
type ChangeEvent struct {
	FileID  string
	Removed bool
	File    *core.FileMeta // May be nil when Removed == true.
	Parents []string
}

// ChangePage represents one page from changes.list.
type ChangePage struct {
	Changes           []ChangeEvent
	NextPageToken     string
	NewStartPageToken string
}

// ChangeFeedClient abstracts Google Drive Changes API (startPageToken / changes.list).
type ChangeFeedClient interface {
	GetStartPageToken(ctx context.Context) (string, error)
	ListChanges(ctx context.Context, pageToken string) (ChangePage, error)
}

// IndexedEntry is a markdown entry collected from VaultIndex.
type IndexedEntry struct {
	File     core.FileMeta
	ParentID string
	RelPath  string
}

type indexState struct {
	items    map[string]core.FileMeta
	parents  map[string]string
	children map[string]map[string]struct{}
}

func newIndexState() indexState {
	return indexState{
		items:    make(map[string]core.FileMeta),
		parents:  make(map[string]string),
		children: make(map[string]map[string]struct{}),
	}
}

func (s *indexState) clone() indexState {
	next := indexState{
		items:    make(map[string]core.FileMeta, len(s.items)),
		parents:  make(map[string]string, len(s.parents)),
		children: make(map[string]map[string]struct{}, len(s.children)),
	}
	for k, v := range s.items {
		next.items[k] = v
	}
	for k, v := range s.parents {
		next.parents[k] = v
	}
	for p, set := range s.children {
		copied := make(map[string]struct{}, len(set))
		for c := range set {
			copied[c] = struct{}{}
		}
		next.children[p] = copied
	}
	return next
}

func (s *indexState) isInVault(vaultRootID, id string) bool {
	if id == "" {
		return false
	}
	if id == vaultRootID {
		return true
	}
	_, ok := s.items[id]
	return ok
}

func (s *indexState) upsert(file core.FileMeta, parentID string) {
	if oldParent, existed := s.parents[file.ID]; existed && oldParent != parentID {
		if siblings, ok := s.children[oldParent]; ok {
			delete(siblings, file.ID)
			if len(siblings) == 0 {
				delete(s.children, oldParent)
			}
		}
	}
	s.items[file.ID] = file
	s.parents[file.ID] = parentID
	if parentID != "" {
		if s.children[parentID] == nil {
			s.children[parentID] = make(map[string]struct{})
		}
		s.children[parentID][file.ID] = struct{}{}
	}
}

func (s *indexState) removeSubtree(rootID string) {
	if oldParent, ok := s.parents[rootID]; ok {
		if siblings, exists := s.children[oldParent]; exists {
			delete(siblings, rootID)
			if len(siblings) == 0 {
				delete(s.children, oldParent)
			}
		}
		delete(s.parents, rootID)
	}

	queue := []string{rootID}
	visited := make(map[string]struct{})
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if _, seen := visited[curr]; seen {
			continue
		}
		visited[curr] = struct{}{}

		if kids, ok := s.children[curr]; ok {
			for kid := range kids {
				queue = append(queue, kid)
				delete(s.parents, kid)
			}
			delete(s.children, curr)
		}
		delete(s.items, curr)
		delete(s.parents, curr)
	}
}

func (s *indexState) pruneUnreachable(vaultRootID string) {
	reachable := make(map[string]struct{}, len(s.items)+1)
	reachable[vaultRootID] = struct{}{}

	queue := []string{vaultRootID}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for kid := range s.children[curr] {
			if _, seen := reachable[kid]; seen {
				continue
			}
			if _, exists := s.items[kid]; !exists {
				continue
			}
			reachable[kid] = struct{}{}
			queue = append(queue, kid)
		}
	}

	for id := range s.items {
		if _, ok := reachable[id]; !ok {
			delete(s.items, id)
			delete(s.parents, id)
		}
	}
	for parentID, kids := range s.children {
		if _, ok := reachable[parentID]; !ok {
			delete(s.children, parentID)
			continue
		}
		for kid := range kids {
			if _, ok := reachable[kid]; !ok {
				delete(kids, kid)
			}
		}
		if len(kids) == 0 {
			delete(s.children, parentID)
		}
	}
}

// VaultIndex is a WAL-synced in-memory Vault index gated by Drive's changes.list API.
// Every read/check operation synchronously calls Sync first and never hides API errors
// behind stale cached data.
type VaultIndex struct {
	client      Client
	vaultRootID string
	maxWorkers  int

	mu          sync.Mutex
	initialized bool
	pageToken   string
	state       indexState
}

// NewVaultIndex creates a VaultIndex for the given client and vaultRootID.
func NewVaultIndex(client Client, vaultRootID string) *VaultIndex {
	return &VaultIndex{
		client:      client,
		vaultRootID: vaultRootID,
		maxWorkers:  defaultMaxScanWorkers,
		state:       newIndexState(),
	}
}

// VaultRootID returns the root folder ID bound to this index.
func (v *VaultIndex) VaultRootID() string {
	return v.vaultRootID
}

// Sync brings the index up to date with Google Drive synchronously.
func (v *VaultIndex) Sync(ctx context.Context) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.syncLocked(ctx)
}

func (v *VaultIndex) syncLocked(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if v.client == nil {
		return errors.New("drive: nil client")
	}
	if v.vaultRootID == "" {
		return errors.New("drive: empty vaultRootID")
	}
	feed, ok := v.client.(ChangeFeedClient)
	if !ok {
		return ErrChangeFeedUnsupported
	}

	if !v.initialized {
		return v.rebuildLocked(ctx, feed)
	}

	changes, newToken, err := v.fetchAllChanges(ctx, feed, v.pageToken)
	if errors.Is(err, ErrInvalidPageToken) {
		return v.rebuildLocked(ctx, feed)
	}
	if err != nil {
		return err
	}

	if len(changes) == 0 {
		if newToken != "" {
			v.pageToken = newToken
		}
		return nil
	}

	nextState := v.state.clone()
	if err := v.applyChanges(ctx, &nextState, changes); err != nil {
		return err
	}

	v.state = nextState
	if newToken != "" {
		v.pageToken = newToken
	}
	return nil
}

func (v *VaultIndex) rebuildLocked(ctx context.Context, feed ChangeFeedClient) error {
	startToken, err := feed.GetStartPageToken(ctx)
	if err != nil {
		return fmt.Errorf("vault index get start page token: %w", err)
	}
	if startToken == "" {
		return errors.New("vault index: empty start page token")
	}

	scanned, err := v.scanSubtree(ctx, v.vaultRootID)
	if err != nil {
		return fmt.Errorf("vault index initial scan: %w", err)
	}

	v.state = scanned
	v.pageToken = startToken
	v.initialized = true
	return nil
}

func (v *VaultIndex) fetchAllChanges(ctx context.Context, feed ChangeFeedClient, startToken string) ([]ChangeEvent, string, error) {
	token := startToken
	var all []ChangeEvent
	var finalToken string

	for {
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
		page, err := feed.ListChanges(ctx, token)
		if err != nil {
			return nil, "", err
		}
		if len(page.Changes) > 0 {
			all = append(all, page.Changes...)
		}
		if page.NextPageToken == "" {
			finalToken = page.NewStartPageToken
			break
		}
		token = page.NextPageToken
	}

	return all, finalToken, nil
}

func (v *VaultIndex) applyChanges(ctx context.Context, st *indexState, changes []ChangeEvent) error {
	lastIdx := make(map[string]int, len(changes))
	for i, ev := range changes {
		if ev.FileID == "" {
			continue
		}
		lastIdx[ev.FileID] = i
	}

	deduped := make([]ChangeEvent, 0, len(lastIdx))
	for i, ev := range changes {
		if ev.FileID == "" {
			continue
		}
		if lastIdx[ev.FileID] == i {
			deduped = append(deduped, ev)
		}
	}

	wasInVault := make(map[string]bool, len(st.items)+1)
	wasInVault[v.vaultRootID] = true
	for id := range st.items {
		wasInVault[id] = true
	}

	var activeEvents []ChangeEvent
	for _, ev := range deduped {
		if ev.Removed || ev.File == nil || ev.File.Trashed {
			if ev.FileID == v.vaultRootID {
				*st = newIndexState()
				continue
			}
			if _, exists := st.items[ev.FileID]; exists {
				st.removeSubtree(ev.FileID)
			}
			continue
		}
		if ev.FileID == v.vaultRootID {
			continue
		}
		activeEvents = append(activeEvents, ev)
	}

	batchIDs := make(map[string]struct{}, len(activeEvents))
	for _, ev := range activeEvents {
		batchIDs[ev.FileID] = struct{}{}
	}

	for _, ev := range activeEvents {
		meta := *ev.File
		if meta.ID == "" {
			meta.ID = ev.FileID
		}
		parentID := chooseParentID(ev.Parents, v.vaultRootID, st, batchIDs, ev.FileID)
		st.upsert(meta, parentID)
	}

	st.pruneUnreachable(v.vaultRootID)

	var rescanRoots []string
	for _, ev := range activeEvents {
		if wasInVault[ev.FileID] {
			continue
		}
		item, ok := st.items[ev.FileID]
		if !ok || !item.IsFolder() {
			continue
		}
		rescanRoots = append(rescanRoots, ev.FileID)
	}

	for _, folderID := range rescanRoots {
		if hasAncestorInSet(folderID, rescanRoots, st.parents) {
			continue
		}
		sub, err := v.scanSubtree(ctx, folderID)
		if err != nil {
			return fmt.Errorf("vault index rescan moved folder %s: %w", folderID, err)
		}
		for id, meta := range sub.items {
			st.upsert(meta, sub.parents[id])
		}
	}

	return nil
}

func chooseParentID(
	parents []string,
	vaultRootID string,
	st *indexState,
	batchIDs map[string]struct{},
	fileID string,
) string {
	if len(parents) == 0 {
		return st.parents[fileID]
	}
	for _, p := range parents {
		if p == vaultRootID {
			return p
		}
		if _, ok := st.items[p]; ok {
			return p
		}
		if _, ok := batchIDs[p]; ok {
			return p
		}
	}
	return parents[0]
}

func hasAncestorInSet(folderID string, roots []string, parents map[string]string) bool {
	rootSet := make(map[string]struct{}, len(roots))
	for _, r := range roots {
		rootSet[r] = struct{}{}
	}
	curr := parents[folderID]
	seen := make(map[string]struct{})
	for curr != "" {
		if _, loop := seen[curr]; loop {
			return false
		}
		seen[curr] = struct{}{}
		if _, ok := rootSet[curr]; ok {
			return true
		}
		curr = parents[curr]
	}
	return false
}

func (v *VaultIndex) scanSubtree(ctx context.Context, rootID string) (indexState, error) {
	workers := v.maxWorkers
	if workers <= 0 {
		workers = defaultMaxScanWorkers
	}

	scanCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	q := newFolderQueue(rootID)
	stopCancel := context.AfterFunc(scanCtx, q.close)
	defer stopCancel()

	var (
		resMu   sync.Mutex
		st      = newIndexState()
		visited = map[string]struct{}{rootID: {}}

		errOnce  sync.Once
		firstErr error
	)

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for {
				dirID, ok := q.pop()
				if !ok {
					return
				}

				children, err := v.client.ListChildren(scanCtx, dirID)
				if err != nil {
					errOnce.Do(func() {
						firstErr = err
						cancel()
						q.close()
					})
					q.done()
					return
				}

				var subFolders []string
				resMu.Lock()
				for _, child := range children {
					if child.Trashed || child.ID == "" {
						continue
					}
					st.upsert(child, dirID)
					if child.IsFolder() {
						if _, seen := visited[child.ID]; !seen {
							visited[child.ID] = struct{}{}
							subFolders = append(subFolders, child.ID)
						}
					}
				}
				resMu.Unlock()

				if len(subFolders) > 0 {
					q.push(subFolders...)
				}
				q.done()
			}
		}()
	}

	wg.Wait()
	if firstErr != nil {
		return indexState{}, firstErr
	}
	if err := ctx.Err(); err != nil {
		return indexState{}, err
	}
	return st, nil
}

type folderQueue struct {
	mu     sync.Mutex
	cond   *sync.Cond
	items  []string
	active int
	closed bool
}

func newFolderQueue(initial string) *folderQueue {
	q := &folderQueue{items: []string{initial}}
	q.cond = sync.NewCond(&q.mu)
	return q
}

func (q *folderQueue) push(ids ...string) {
	q.mu.Lock()
	if !q.closed {
		q.items = append(q.items, ids...)
		q.cond.Broadcast()
	}
	q.mu.Unlock()
}

func (q *folderQueue) pop() (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 {
		if q.closed || q.active == 0 {
			return "", false
		}
		q.cond.Wait()
	}
	if q.closed {
		return "", false
	}
	id := q.items[0]
	q.items = q.items[1:]
	q.active++
	return id, true
}

func (q *folderQueue) done() {
	q.mu.Lock()
	q.active--
	if q.active == 0 && len(q.items) == 0 {
		q.cond.Broadcast()
	}
	q.mu.Unlock()
}

func (q *folderQueue) close() {
	q.mu.Lock()
	q.closed = true
	q.cond.Broadcast()
	q.mu.Unlock()
}

// ListChildren synchronously runs Sync and returns direct children of parentID.
func (v *VaultIndex) ListChildren(ctx context.Context, parentID string) ([]core.FileMeta, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if err := v.syncLocked(ctx); err != nil {
		return nil, err
	}
	return v.childrenAfterSyncLocked(parentID)
}

// ChildrenSnapshot returns direct children from the already-synced index without issuing
// an extra changes.list call (used immediately after a synced write + RecordUpsert).
func (v *VaultIndex) ChildrenSnapshot(parentID string) ([]core.FileMeta, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.initialized {
		return nil, ErrNotFound
	}
	return v.childrenAfterSyncLocked(parentID)
}

func (v *VaultIndex) childrenAfterSyncLocked(parentID string) ([]core.FileMeta, error) {
	if parentID == "" {
		parentID = v.vaultRootID
	}
	if !v.state.isInVault(v.vaultRootID, parentID) {
		return nil, ErrNotFound
	}
	return v.childrenSliceLocked(parentID), nil
}

// ResolvePath synchronously runs Sync and resolves a vault-relative "/" path in memory.
func (v *VaultIndex) ResolvePath(ctx context.Context, relPath string) (core.FileMeta, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if err := v.syncLocked(ctx); err != nil {
		return core.FileMeta{}, err
	}
	return v.resolvePathLocked(relPath)
}

// ResolvePathSnapshot resolves a vault-relative "/" path from the already-synced index.
func (v *VaultIndex) ResolvePathSnapshot(relPath string) (core.FileMeta, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.initialized {
		return core.FileMeta{}, ErrNotFound
	}
	return v.resolvePathLocked(relPath)
}

func (v *VaultIndex) resolvePathLocked(relPath string) (core.FileMeta, error) {
	cleaned := strings.Trim(path.Clean("/"+strings.TrimSpace(relPath)), "/")
	if cleaned == "" || cleaned == "." {
		return core.FileMeta{}, ErrNotFound
	}

	segments := strings.Split(cleaned, "/")
	currParent := v.vaultRootID
	var currMeta core.FileMeta

	for i, seg := range segments {
		if seg == "" || seg == "." || seg == ".." {
			return core.FileMeta{}, ErrNotFound
		}

		var matched []core.FileMeta
		for childID := range v.state.children[currParent] {
			if item, ok := v.state.items[childID]; ok && item.Name == seg {
				matched = append(matched, item)
			}
		}
		if len(matched) == 0 {
			return core.FileMeta{}, ErrNotFound
		}

		isLast := i == len(segments)-1
		sort.Slice(matched, func(a, b int) bool {
			if !isLast && matched[a].IsFolder() != matched[b].IsFolder() {
				return matched[a].IsFolder()
			}
			return matched[a].ID < matched[b].ID
		})

		currMeta = matched[0]
		if !isLast && !currMeta.IsFolder() {
			return core.FileMeta{}, ErrNotFound
		}
		currParent = currMeta.ID
	}

	return currMeta, nil
}

// CollectMarkdownUnder synchronously runs Sync and recursively collects markdown files under folderID.
func (v *VaultIndex) CollectMarkdownUnder(ctx context.Context, folderID string) ([]IndexedEntry, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if err := v.syncLocked(ctx); err != nil {
		return nil, err
	}
	return v.collectMarkdownLocked(folderID)
}

// CollectMarkdownSnapshot collects markdown files from the already-synced index (used right after a synced write).
func (v *VaultIndex) CollectMarkdownSnapshot(folderID string) ([]IndexedEntry, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if !v.initialized {
		return nil, ErrNotFound
	}
	return v.collectMarkdownLocked(folderID)
}

func (v *VaultIndex) collectMarkdownLocked(folderID string) ([]IndexedEntry, error) {
	if folderID == "" {
		folderID = v.vaultRootID
	}
	if !v.state.isInVault(v.vaultRootID, folderID) {
		return nil, ErrNotFound
	}

	var entries []IndexedEntry
	visited := map[string]struct{}{folderID: {}}

	var walk func(dirID, prefix string)
	walk = func(dirID, prefix string) {
		kids := v.childrenSliceLocked(dirID)
		for _, item := range kids {
			rel := item.Name
			if prefix != "" {
				rel = prefix + "/" + item.Name
			}
			if item.IsFolder() {
				if _, seen := visited[item.ID]; seen {
					continue
				}
				visited[item.ID] = struct{}{}
				walk(item.ID, rel)
				continue
			}
			if item.IsMarkdown() {
				entries = append(entries, IndexedEntry{
					File:     item,
					ParentID: dirID,
					RelPath:  rel,
				})
			}
		}
	}

	walk(folderID, "")

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].RelPath != entries[j].RelPath {
			return entries[i].RelPath < entries[j].RelPath
		}
		return entries[i].File.ID < entries[j].File.ID
	})

	return entries, nil
}

// CheckSaveState synchronously runs Sync and returns the latest metadata for fileID
// along with all siblings under parentID in a single changes.list round-trip.
func (v *VaultIndex) CheckSaveState(
	ctx context.Context,
	fileID, parentID string,
) (remote core.FileMeta, found bool, siblings []core.FileMeta, err error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if err = v.syncLocked(ctx); err != nil {
		return core.FileMeta{}, false, nil, err
	}

	if fileID != "" {
		remote, found = v.state.items[fileID]
	}

	targetParent := parentID
	if targetParent == "" {
		if found {
			targetParent = v.state.parents[fileID]
		} else {
			targetParent = v.vaultRootID
		}
	}

	if v.state.isInVault(v.vaultRootID, targetParent) {
		siblings = v.childrenSliceLocked(targetParent)
	}
	return remote, found, siblings, nil
}

// RecordUpsert updates the in-memory index immediately after a successful Drive write.
func (v *VaultIndex) RecordUpsert(file core.FileMeta, parentID string) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if !v.initialized || file.ID == "" || file.ID == v.vaultRootID {
		return
	}
	if file.Trashed {
		v.state.removeSubtree(file.ID)
		return
	}
	if parentID == "" {
		parentID = v.state.parents[file.ID]
	}
	if !v.state.isInVault(v.vaultRootID, parentID) {
		v.state.removeSubtree(file.ID)
		return
	}
	v.state.upsert(file, parentID)
}

// RecordMove updates the in-memory index immediately after a successful Drive move.
func (v *VaultIndex) RecordMove(file core.FileMeta, oldParentID, newParentID string) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if !v.initialized || file.ID == "" || file.ID == v.vaultRootID {
		return
	}
	if oldParentID != "" {
		if siblings, ok := v.state.children[oldParentID]; ok {
			delete(siblings, file.ID)
			if len(siblings) == 0 {
				delete(v.state.children, oldParentID)
			}
		}
	}
	if file.Trashed || !v.state.isInVault(v.vaultRootID, newParentID) {
		v.state.removeSubtree(file.ID)
		return
	}
	v.state.upsert(file, newParentID)
}

// Invalidate drops all indexed state so the next Sync performs a full rebuild.
func (v *VaultIndex) Invalidate() {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.initialized = false
	v.pageToken = ""
	v.state = newIndexState()
}

func (v *VaultIndex) childrenSliceLocked(parentID string) []core.FileMeta {
	kidSet := v.state.children[parentID]
	out := make([]core.FileMeta, 0, len(kidSet))
	for id := range kidSet {
		if item, ok := v.state.items[id]; ok {
			out = append(out, item)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].IsFolder() != out[j].IsFolder() {
			return out[i].IsFolder()
		}
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}
