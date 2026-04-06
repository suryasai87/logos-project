// Copyright 2024 The LOGOS Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package audit

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/logos-project/logos/pkg/storage"
)

var (
	ErrTamperedChain = errors.New("audit: hash chain verification failed")
	ErrEmptyChain    = errors.New("audit: empty entry chain")
)

// AuditLogger wraps an AuditStore and adds hash-chain integrity to every
// appended entry.
type AuditLogger struct {
	mu       sync.Mutex
	store    storage.AuditStore
	prevHash string // hash of the last appended entry
}

// NewAuditLogger creates an AuditLogger backed by the given store.
func NewAuditLogger(store storage.AuditStore) *AuditLogger {
	return &AuditLogger{store: store}
}

// Log appends an audit entry, computing the SHA-256 chain hash before storage.
func (l *AuditLogger) Log(ctx context.Context, entry storage.AuditEntry) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	entry.PrevHash = l.prevHash

	// Compute this entry's hash so the next entry can reference it.
	h := hashEntry(entry)
	l.prevHash = h

	return l.store.Append(ctx, entry)
}

// Query delegates to the underlying store's Query method.
func (l *AuditLogger) Query(ctx context.Context, filter storage.AuditFilter) ([]storage.AuditEntry, error) {
	return l.store.Query(ctx, filter)
}

// ---------- Hash-chain verification ----------

// VerifyChain checks that every entry's PrevHash matches the hash of the
// preceding entry. The entries slice must be in chronological order.
// Returns (true, nil) when the chain is intact.
func VerifyChain(entries []storage.AuditEntry) (bool, error) {
	if len(entries) == 0 {
		return false, ErrEmptyChain
	}

	for i := 1; i < len(entries); i++ {
		expected := hashEntry(entries[i-1])
		if entries[i].PrevHash != expected {
			return false, fmt.Errorf(
				"%w: entry %d (%s) expected prev_hash %s, got %s",
				ErrTamperedChain, i, entries[i].ID, expected, entries[i].PrevHash,
			)
		}
	}
	return true, nil
}

// hashEntry produces a deterministic SHA-256 hex digest of the entry's
// content fields (excluding PrevHash itself, which is an output).
func hashEntry(e storage.AuditEntry) string {
	data := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s",
		e.ID,
		e.Timestamp.UTC().Format(time.RFC3339Nano),
		e.UserID,
		e.Action,
		e.ResourceType,
		e.ResourceID,
		e.Details,
	)
	sum := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", sum)
}
