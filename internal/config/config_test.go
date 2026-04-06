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

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load('') unexpected error: %v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("default port = %d, want 8080", cfg.Server.Port)
	}
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("default host = %q, want %q", cfg.Server.Host, "0.0.0.0")
	}
	if cfg.LogLevel != "info" {
		t.Errorf("default log_level = %q, want %q", cfg.LogLevel, "info")
	}
	if cfg.Auth.Type != "none" {
		t.Errorf("default auth type = %q, want %q", cfg.Auth.Type, "none")
	}
	if cfg.Storage.Type != "sqlite" {
		t.Errorf("default storage type = %q, want %q", cfg.Storage.Type, "sqlite")
	}
}

func TestLoadFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	data := []byte(`{
		"server": {"host": "127.0.0.1", "port": 9090, "tls": true},
		"storage": {"type": "postgres", "dsn": "postgres://localhost/logos"},
		"catalog": "main",
		"schema": "public",
		"log_level": "debug",
		"auth": {"type": "oauth", "oauth_issuer": "https://issuer.example.com", "oauth_audience": "logos-api"}
	}`)
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("writing test config: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load(%q) unexpected error: %v", path, err)
	}
	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("host = %q, want %q", cfg.Server.Host, "127.0.0.1")
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("port = %d, want 9090", cfg.Server.Port)
	}
	if !cfg.Server.TLS {
		t.Error("tls = false, want true")
	}
	if cfg.Storage.Type != "postgres" {
		t.Errorf("storage type = %q, want %q", cfg.Storage.Type, "postgres")
	}
	if cfg.Storage.DSN != "postgres://localhost/logos" {
		t.Errorf("storage dsn = %q, want %q", cfg.Storage.DSN, "postgres://localhost/logos")
	}
	if cfg.Catalog != "main" {
		t.Errorf("catalog = %q, want %q", cfg.Catalog, "main")
	}
	if cfg.Schema != "public" {
		t.Errorf("schema = %q, want %q", cfg.Schema, "public")
	}
	if cfg.Auth.Type != "oauth" {
		t.Errorf("auth type = %q, want %q", cfg.Auth.Type, "oauth")
	}
	if cfg.Auth.OAuthIssuer != "https://issuer.example.com" {
		t.Errorf("oauth issuer = %q, want %q", cfg.Auth.OAuthIssuer, "https://issuer.example.com")
	}
}

func TestEnvOverrides(t *testing.T) {
	// Set env vars, clean up after test.
	envs := map[string]string{
		"LOGOS_SERVER_HOST":          "10.0.0.1",
		"LOGOS_SERVER_PORT":          "3000",
		"LOGOS_SERVER_TLS":           "true",
		"LOGOS_STORAGE_TYPE":         "mysql",
		"LOGOS_STORAGE_DSN":          "mysql://localhost/logos",
		"LOGOS_CATALOG":              "analytics",
		"LOGOS_SCHEMA":               "gold",
		"LOGOS_LOG_LEVEL":            "warn",
		"LOGOS_AUTH_TYPE":            "oauth",
		"LOGOS_AUTH_OAUTH_ISSUER":    "https://auth.test",
		"LOGOS_AUTH_OAUTH_AUDIENCE":  "test-aud",
	}
	for k, v := range envs {
		t.Setenv(k, v)
	}

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load('') unexpected error: %v", err)
	}
	if cfg.Server.Host != "10.0.0.1" {
		t.Errorf("host = %q, want %q", cfg.Server.Host, "10.0.0.1")
	}
	if cfg.Server.Port != 3000 {
		t.Errorf("port = %d, want 3000", cfg.Server.Port)
	}
	if !cfg.Server.TLS {
		t.Error("tls = false, want true")
	}
	if cfg.Storage.Type != "mysql" {
		t.Errorf("storage type = %q, want %q", cfg.Storage.Type, "mysql")
	}
	if cfg.Storage.DSN != "mysql://localhost/logos" {
		t.Errorf("storage dsn = %q, want %q", cfg.Storage.DSN, "mysql://localhost/logos")
	}
	if cfg.Catalog != "analytics" {
		t.Errorf("catalog = %q, want %q", cfg.Catalog, "analytics")
	}
	if cfg.Schema != "gold" {
		t.Errorf("schema = %q, want %q", cfg.Schema, "gold")
	}
	if cfg.LogLevel != "warn" {
		t.Errorf("log_level = %q, want %q", cfg.LogLevel, "warn")
	}
	if cfg.Auth.OAuthIssuer != "https://auth.test" {
		t.Errorf("oauth issuer = %q, want %q", cfg.Auth.OAuthIssuer, "https://auth.test")
	}
	if cfg.Auth.OAuthAudience != "test-aud" {
		t.Errorf("oauth audience = %q, want %q", cfg.Auth.OAuthAudience, "test-aud")
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load("/nonexistent/config.json")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte(`{not json}`), 0644); err != nil {
		t.Fatalf("writing test file: %v", err)
	}
	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}
