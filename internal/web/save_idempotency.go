package web

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"sync"
	"time"

	"vaultedit/internal/drive"
)

const saveReplayTTL = 20 * time.Minute

type saveOperation struct {
	done        chan struct{}
	fingerprint [32]byte
	result      drive.SaveResult
	err         error
	createdAt   time.Time
	once        sync.Once
}

// saveOnce ensures a repeated request for the same editor mutation does not
// create numbered copies while the first Drive write is still completing.
// Completed results are retained briefly to cover lost HTTP responses/retries.
func (a *apiServer) saveOnce(ctx context.Context, req saveRequest, execute func() (drive.SaveResult, error)) (drive.SaveResult, bool, error) {
	var empty drive.SaveResult
	if req.ClientMutationID == "" {
		result, err := execute()
		return result, false, err
	}
	if !safeDiagnosticToken.MatchString(req.ClientMutationID) {
		return empty, true, nil
	}
	payload, _ := json.Marshal(struct {
		ParentID string
		Name     string
		Content  string
		Snapshot any
	}{req.ParentID, req.Name, req.Content, req.Snapshot})
	digest := sha256.Sum256(payload)
	now := time.Now()
	a.saveMu.Lock()
	if a.saveOperations == nil {
		a.saveOperations = make(map[string]*saveOperation)
	}
	for k, v := range a.saveOperations {
		select {
		case <-v.done:
			if now.Sub(v.createdAt) > saveReplayTTL {
				delete(a.saveOperations, k)
			}
		default:
		}
	}
	if existing, ok := a.saveOperations[req.ClientMutationID]; ok {
		if existing.fingerprint != digest {
			a.saveMu.Unlock()
			return empty, true, nil
		}
		a.saveMu.Unlock()
		select {
		case <-ctx.Done():
			return empty, false, ctx.Err()
		case <-existing.done:
			return existing.result, false, existing.err
		}
	}
	op := &saveOperation{done: make(chan struct{}), fingerprint: digest, createdAt: now}
	a.saveOperations[req.ClientMutationID] = op
	a.saveMu.Unlock()
	// Always release waiting requests, including if the underlying Drive
	// adapter panics unexpectedly; the panic is still propagated.
	defer op.once.Do(func() { close(op.done) })
	result, err := execute()
	a.saveMu.Lock()
	op.result, op.err = result, err
	if err != nil {
		delete(a.saveOperations, req.ClientMutationID)
	}
	op.once.Do(func() { close(op.done) })
	a.saveMu.Unlock()
	return result, false, err
}
