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
	"errors"
	"sync"
)

// Permission defines access to a specific resource type and action.
type Permission struct {
	Resource string `json:"resource"` // ontology, entity, sparql, admin
	Action   string `json:"action"`   // read, write, delete, execute
	Scope    string `json:"scope"`    // specific ontology ID or "*" for all
}

// Role groups a set of permissions under a named identity.
type Role struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Permissions []Permission `json:"permissions"`
}

// Policy holds all roles and user-to-role mappings.
type Policy struct {
	Roles     []Role              `json:"roles"`
	UserRoles map[string][]string `json:"user_roles"` // userID -> roleIDs
}

// ---------- Built-in roles ----------

// BuiltinAdmin has full access to every resource and action.
var BuiltinAdmin = Role{
	ID:   "admin",
	Name: "Admin",
	Permissions: []Permission{
		{Resource: "*", Action: "*", Scope: "*"},
	},
}

// BuiltinEditor can read and write all resources.
var BuiltinEditor = Role{
	ID:   "editor",
	Name: "Editor",
	Permissions: []Permission{
		{Resource: "*", Action: "read", Scope: "*"},
		{Resource: "*", Action: "write", Scope: "*"},
	},
}

// BuiltinViewer can only read resources.
var BuiltinViewer = Role{
	ID:   "viewer",
	Name: "Viewer",
	Permissions: []Permission{
		{Resource: "*", Action: "read", Scope: "*"},
	},
}

// BuiltinAuditor can read resources and execute audit queries.
var BuiltinAuditor = Role{
	ID:   "auditor",
	Name: "Auditor",
	Permissions: []Permission{
		{Resource: "*", Action: "read", Scope: "*"},
		{Resource: "admin", Action: "execute", Scope: "*"},
	},
}

// DefaultRoles returns the four built-in roles.
func DefaultRoles() []Role {
	return []Role{BuiltinAdmin, BuiltinEditor, BuiltinViewer, BuiltinAuditor}
}

// ---------- Enforcer ----------

var (
	ErrUnknownUser = errors.New("rbac: unknown user")
	ErrDenied      = errors.New("rbac: access denied")
)

// Enforcer evaluates access-control decisions against a Policy.
type Enforcer struct {
	mu     sync.RWMutex
	policy *Policy
	// index: roleID -> *Role for fast lookup
	roles map[string]*Role
}

// NewEnforcer creates an Enforcer backed by the given policy.
func NewEnforcer(policy *Policy) *Enforcer {
	e := &Enforcer{policy: policy}
	e.buildIndex()
	return e
}

func (e *Enforcer) buildIndex() {
	e.roles = make(map[string]*Role, len(e.policy.Roles))
	for i := range e.policy.Roles {
		r := &e.policy.Roles[i]
		e.roles[r.ID] = r
	}
}

// Enforce checks whether userID may perform action on resource within scope.
// It returns (true, nil) if allowed, (false, nil) if denied, or (false, err)
// when the user is unknown.
func (e *Enforcer) Enforce(userID, resource, action, scope string) (bool, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	roleIDs, ok := e.policy.UserRoles[userID]
	if !ok {
		return false, ErrUnknownUser
	}

	for _, rid := range roleIDs {
		role, exists := e.roles[rid]
		if !exists {
			continue
		}
		for _, p := range role.Permissions {
			if matchesPermission(p, resource, action, scope) {
				return true, nil
			}
		}
	}
	return false, nil
}

// matchesPermission returns true when a permission grants the requested access.
func matchesPermission(p Permission, resource, action, scope string) bool {
	if p.Resource != "*" && p.Resource != resource {
		return false
	}
	if p.Action != "*" && p.Action != action {
		return false
	}
	if p.Scope != "*" && p.Scope != scope {
		return false
	}
	return true
}
