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

package crypto

import (
	"crypto/sha256"
	"testing"
)

func TestNewChainIsEmpty(t *testing.T) {
	c := NewChain()
	if c.Len() != 0 {
		t.Errorf("new chain length = %d, want 0", c.Len())
	}
	if !c.Verify() {
		t.Error("empty chain should verify as true")
	}
}

func TestAppendAndLen(t *testing.T) {
	c := NewChain()
	c.Append([]byte("first"))
	c.Append([]byte("second"))
	c.Append([]byte("third"))

	if c.Len() != 3 {
		t.Errorf("chain length = %d, want 3", c.Len())
	}
}

func TestAppendReturnsDeterministicHash(t *testing.T) {
	c1 := NewChain()
	c2 := NewChain()

	h1 := c1.Append([]byte("hello"))
	h2 := c2.Append([]byte("hello"))

	if h1 != h2 {
		t.Error("same data on fresh chains should produce same hash")
	}
}

func TestAppendHashDependsOnPrevious(t *testing.T) {
	c := NewChain()
	_ = c.Append([]byte("first"))
	h2 := c.Append([]byte("second"))

	// A fresh chain with only "second" should produce a different hash.
	fresh := NewChain()
	hFresh := fresh.Append([]byte("second"))

	if h2 == hFresh {
		t.Error("hash should depend on previous entry; got same hash for different chains")
	}
}

func TestFirstEntryHash(t *testing.T) {
	c := NewChain()
	got := c.Append([]byte("data"))

	// First entry: SHA-256(zero_hash || data)
	h := sha256.New()
	h.Write(make([]byte, sha256.Size)) // zero hash
	h.Write([]byte("data"))
	var want [sha256.Size]byte
	copy(want[:], h.Sum(nil))

	if got != want {
		t.Errorf("first entry hash mismatch:\n  got  %x\n  want %x", got, want)
	}
}

func TestVerifyValidChain(t *testing.T) {
	c := NewChain()
	for i := 0; i < 100; i++ {
		c.Append([]byte{byte(i)})
	}
	if !c.Verify() {
		t.Error("valid chain should verify as true")
	}
}

func TestVerifyDetectsTampering(t *testing.T) {
	c := NewChain()
	c.Append([]byte("alpha"))
	c.Append([]byte("beta"))
	c.Append([]byte("gamma"))

	// Tamper with the second entry's data directly.
	c.entries[1].Data = []byte("TAMPERED")

	if c.Verify() {
		t.Error("tampered chain should verify as false")
	}
}

func TestAppendCopiesData(t *testing.T) {
	c := NewChain()
	data := []byte("original")
	c.Append(data)

	// Mutate the caller's slice after appending.
	data[0] = 'X'

	if !c.Verify() {
		t.Error("chain should be unaffected by caller mutating input slice")
	}
}
