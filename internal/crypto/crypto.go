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

// Package crypto provides a SHA-256 hash chain for tamper-evident audit logs.
package crypto

import (
	"crypto/sha256"
	"sync"
)

// entry is a single link in the hash chain.
type entry struct {
	Data []byte
	Hash [sha256.Size]byte
}

// HashChain is a tamper-evident, append-only chain of SHA-256 hashes.
// Each entry's hash covers the previous hash concatenated with the new data,
// forming a Merkle-style sequential chain.
type HashChain struct {
	mu      sync.RWMutex
	entries []entry
}

// NewChain returns an empty HashChain ready for use.
func NewChain() *HashChain {
	return &HashChain{}
}

// Append adds data to the chain and returns the resulting hash.
// The hash is computed as SHA-256(previous_hash || data). For the first entry,
// previous_hash is the zero hash.
func (c *HashChain) Append(data []byte) [sha256.Size]byte {
	c.mu.Lock()
	defer c.mu.Unlock()

	var prev [sha256.Size]byte
	if len(c.entries) > 0 {
		prev = c.entries[len(c.entries)-1].Hash
	}

	h := sha256.New()
	h.Write(prev[:])
	h.Write(data)

	var hash [sha256.Size]byte
	copy(hash[:], h.Sum(nil))

	// Store a copy of data so the caller cannot mutate the chain.
	stored := make([]byte, len(data))
	copy(stored, data)

	c.entries = append(c.entries, entry{Data: stored, Hash: hash})
	return hash
}

// Len returns the number of entries in the chain.
func (c *HashChain) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.entries)
}

// Verify recomputes every hash in the chain and returns true only if all
// entries are consistent (i.e. no data has been tampered with).
func (c *HashChain) Verify() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var prev [sha256.Size]byte
	for _, e := range c.entries {
		h := sha256.New()
		h.Write(prev[:])
		h.Write(e.Data)

		var expected [sha256.Size]byte
		copy(expected[:], h.Sum(nil))

		if expected != e.Hash {
			return false
		}
		prev = e.Hash
	}
	return true
}
