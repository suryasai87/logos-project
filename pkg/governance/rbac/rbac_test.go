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

package rbac

import (
	"testing"
)

func newTestPolicy() *Policy {
	return &Policy{
		Roles: DefaultRoles(),
		UserRoles: map[string][]string{
			"alice": {"admin"},
			"bob":   {"viewer"},
			"carol": {"editor"},
			"dave":  {"auditor"},
			"eve":   {"scoped-reader"},
		},
	}
}

func withScopedRole(p *Policy) *Policy {
	p.Roles = append(p.Roles, Role{
		ID:   "scoped-reader",
		Name: "Scoped Reader",
		Permissions: []Permission{
			{Resource: "ontology", Action: "read", Scope: "onto-123"},
		},
	})
	return p
}

func TestAdminCanDoEverything(t *testing.T) {
	e := NewEnforcer(newTestPolicy())
	cases := []struct {
		resource, action, scope string
	}{
		{"ontology", "read", "*"},
		{"ontology", "write", "onto-1"},
		{"entity", "delete", "*"},
		{"sparql", "execute", "*"},
		{"admin", "write", "*"},
	}
	for _, tc := range cases {
		ok, err := e.Enforce("alice", tc.resource, tc.action, tc.scope)
		if err != nil {
			t.Fatalf("admin enforce error: %v", err)
		}
		if !ok {
			t.Errorf("admin should be allowed %s/%s/%s", tc.resource, tc.action, tc.scope)
		}
	}
}

func TestViewerCannotWrite(t *testing.T) {
	e := NewEnforcer(newTestPolicy())

	// Viewer can read.
	ok, err := e.Enforce("bob", "ontology", "read", "*")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("viewer should be able to read")
	}

	// Viewer cannot write.
	ok, err = e.Enforce("bob", "ontology", "write", "*")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("viewer should NOT be able to write")
	}

	// Viewer cannot delete.
	ok, err = e.Enforce("bob", "entity", "delete", "*")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("viewer should NOT be able to delete")
	}
}

func TestScopedPermission(t *testing.T) {
	p := withScopedRole(newTestPolicy())
	e := NewEnforcer(p)

	// Eve can read ontology onto-123.
	ok, err := e.Enforce("eve", "ontology", "read", "onto-123")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("eve should read onto-123")
	}

	// Eve cannot read a different ontology.
	ok, err = e.Enforce("eve", "ontology", "read", "onto-999")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("eve should NOT read onto-999")
	}

	// Eve cannot write even to the allowed ontology.
	ok, err = e.Enforce("eve", "ontology", "write", "onto-123")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("eve should NOT write onto-123")
	}
}

func TestUnknownUserDenied(t *testing.T) {
	e := NewEnforcer(newTestPolicy())

	ok, err := e.Enforce("unknown-user", "ontology", "read", "*")
	if err != ErrUnknownUser {
		t.Fatalf("expected ErrUnknownUser, got %v", err)
	}
	if ok {
		t.Error("unknown user should not be allowed")
	}
}

func TestEditorCanReadAndWrite(t *testing.T) {
	e := NewEnforcer(newTestPolicy())

	ok, err := e.Enforce("carol", "ontology", "read", "*")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("editor should read")
	}

	ok, err = e.Enforce("carol", "entity", "write", "*")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("editor should write")
	}

	// Editor cannot delete.
	ok, err = e.Enforce("carol", "entity", "delete", "*")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("editor should NOT delete")
	}
}

func TestAuditorCanExecuteAdmin(t *testing.T) {
	e := NewEnforcer(newTestPolicy())

	ok, err := e.Enforce("dave", "admin", "execute", "*")
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Error("auditor should be able to execute admin queries")
	}

	// Auditor cannot write.
	ok, err = e.Enforce("dave", "ontology", "write", "*")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("auditor should NOT write")
	}
}
