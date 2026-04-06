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
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/logos-project/logos/pkg/storage"
	"github.com/logos-project/logos/pkg/storage/memory"
)

func newLogger() *AuditLogger {
	return NewAuditLogger(memory.NewAuditStore())
}

func TestLogAndRetrieve(t *testing.T) {
	ctx := context.Background()
	l := newLogger()

	entries := []storage.AuditEntry{
		{ID: "e1", UserID: "alice", Action: "create", ResourceType: "ontology", ResourceID: "onto-1", Details: "created ontology"},
		{ID: "e2", UserID: "bob", Action: "update", ResourceType: "entity", ResourceID: "ent-1", Details: "updated entity"},
		{ID: "e3", UserID: "alice", Action: "delete", ResourceType: "ontology", ResourceID: "onto-2", Details: "deleted ontology"},
	}
	for _, e := range entries {
		if err := l.Log(ctx, e); err != nil {
			t.Fatalf("Log error: %v", err)
		}
	}

	// Retrieve all.
	got, err := l.Query(ctx, storage.AuditFilter{})
	if err != nil {
		t.Fatalf("Query error: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(got))
	}
}

func TestHashChainVerificationPasses(t *testing.T) {
	ctx := context.Background()
	l := newLogger()

	for i := 0; i < 5; i++ {
		e := storage.AuditEntry{
			ID:           fmt.Sprintf("e%d", i),
			UserID:       "alice",
			Action:       "create",
			ResourceType: "ontology",
			ResourceID:   fmt.Sprintf("onto-%d", i),
			Timestamp:    time.Now().UTC().Add(time.Duration(i) * time.Second),
		}
		if err := l.Log(ctx, e); err != nil {
			t.Fatalf("Log error: %v", err)
		}
	}

	got, err := l.Query(ctx, storage.AuditFilter{})
	if err != nil {
		t.Fatal(err)
	}

	ok, err := VerifyChain(got)
	if err != nil {
		t.Fatalf("VerifyChain error: %v", err)
	}
	if !ok {
		t.Fatal("expected chain to be valid")
	}
}

func TestTamperedEntryDetected(t *testing.T) {
	ctx := context.Background()
	l := newLogger()

	for i := 0; i < 3; i++ {
		e := storage.AuditEntry{
			ID:           fmt.Sprintf("e%d", i),
			UserID:       "alice",
			Action:       "create",
			ResourceType: "ontology",
			ResourceID:   fmt.Sprintf("onto-%d", i),
			Timestamp:    time.Now().UTC().Add(time.Duration(i) * time.Second),
		}
		if err := l.Log(ctx, e); err != nil {
			t.Fatal(err)
		}
	}

	got, err := l.Query(ctx, storage.AuditFilter{})
	if err != nil {
		t.Fatal(err)
	}

	// Tamper with the second entry.
	got[1].Action = "TAMPERED"

	ok, verr := VerifyChain(got)
	if ok {
		t.Fatal("expected chain verification to fail after tampering")
	}
	if !errors.Is(verr, ErrTamperedChain) {
		t.Fatalf("expected ErrTamperedChain, got %v", verr)
	}
}

func TestFilterByUser(t *testing.T) {
	ctx := context.Background()
	l := newLogger()

	_ = l.Log(ctx, storage.AuditEntry{ID: "e1", UserID: "alice", Action: "create", ResourceType: "ontology", ResourceID: "o1"})
	_ = l.Log(ctx, storage.AuditEntry{ID: "e2", UserID: "bob", Action: "update", ResourceType: "entity", ResourceID: "e1"})
	_ = l.Log(ctx, storage.AuditEntry{ID: "e3", UserID: "alice", Action: "delete", ResourceType: "ontology", ResourceID: "o2"})

	got, err := l.Query(ctx, storage.AuditFilter{UserID: "alice"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 entries for alice, got %d", len(got))
	}
	for _, e := range got {
		if e.UserID != "alice" {
			t.Errorf("unexpected user %s", e.UserID)
		}
	}
}

func TestFilterByAction(t *testing.T) {
	ctx := context.Background()
	l := newLogger()

	_ = l.Log(ctx, storage.AuditEntry{ID: "e1", UserID: "alice", Action: "create", ResourceType: "ontology", ResourceID: "o1"})
	_ = l.Log(ctx, storage.AuditEntry{ID: "e2", UserID: "bob", Action: "update", ResourceType: "entity", ResourceID: "e1"})

	got, err := l.Query(ctx, storage.AuditFilter{Action: "update"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(got))
	}
	if got[0].Action != "update" {
		t.Errorf("expected action update, got %s", got[0].Action)
	}
}

func TestFilterByTimeRange(t *testing.T) {
	ctx := context.Background()
	l := newLogger()

	base := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		e := storage.AuditEntry{
			ID:           fmt.Sprintf("e%d", i),
			UserID:       "alice",
			Action:       "create",
			ResourceType: "ontology",
			ResourceID:   fmt.Sprintf("o%d", i),
			Timestamp:    base.Add(time.Duration(i) * time.Hour),
		}
		if err := l.Log(ctx, e); err != nil {
			t.Fatal(err)
		}
	}

	// Query entries between hour 1 and hour 3.
	since := base.Add(1 * time.Hour)
	until := base.Add(3*time.Hour + time.Second)
	got, err := l.Query(ctx, storage.AuditFilter{Since: since, Until: until})
	if err != nil {
		t.Fatal(err)
	}
	// Expect entries at hours 1, 2, 3.
	if len(got) < 2 {
		t.Fatalf("expected at least 2 entries in time range, got %d", len(got))
	}
	for _, e := range got {
		if e.Timestamp.Before(since) || e.Timestamp.After(until) {
			t.Errorf("entry %s timestamp %v outside range [%v, %v]", e.ID, e.Timestamp, since, until)
		}
	}
}
