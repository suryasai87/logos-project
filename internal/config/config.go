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

// Package config handles loading and validating LOGOS server configuration.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// Config is the top-level configuration for the LOGOS server.
type Config struct {
	Server   ServerConfig  `json:"server"`
	Storage  StorageConfig `json:"storage"`
	Catalog  string        `json:"catalog"`
	Schema   string        `json:"schema"`
	LogLevel string        `json:"log_level"`
	Auth     AuthConfig    `json:"auth"`
}

// ServerConfig holds network listener settings.
type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	TLS  bool   `json:"tls"`
}

// StorageConfig defines the backing store.
type StorageConfig struct {
	Type string `json:"type"`
	DSN  string `json:"dsn"`
}

// AuthConfig holds authentication settings.
type AuthConfig struct {
	Type          string `json:"type"`
	OAuthIssuer   string `json:"oauth_issuer"`
	OAuthAudience string `json:"oauth_audience"`
}

// defaults returns a Config populated with sane defaults.
func defaults() Config {
	return Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},
		Storage: StorageConfig{
			Type: "sqlite",
		},
		LogLevel: "info",
		Auth: AuthConfig{
			Type: "none",
		},
	}
}

// Load reads configuration from the JSON file at path (may be empty) and
// applies environment-variable overrides using the LOGOS_ prefix.
func Load(path string) (*Config, error) {
	cfg := defaults()

	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("reading config file: %w", err)
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parsing config file: %w", err)
		}
	}

	// Environment variable overrides (LOGOS_ prefix).
	applyEnvOverrides(&cfg)

	return &cfg, nil
}

// applyEnvOverrides reads LOGOS_* environment variables and overrides the
// corresponding Config fields when set.
func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("LOGOS_SERVER_HOST"); v != "" {
		cfg.Server.Host = v
	}
	if v := os.Getenv("LOGOS_SERVER_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = port
		}
	}
	if v := os.Getenv("LOGOS_SERVER_TLS"); v != "" {
		cfg.Server.TLS = v == "true" || v == "1"
	}
	if v := os.Getenv("LOGOS_STORAGE_TYPE"); v != "" {
		cfg.Storage.Type = v
	}
	if v := os.Getenv("LOGOS_STORAGE_DSN"); v != "" {
		cfg.Storage.DSN = v
	}
	if v := os.Getenv("LOGOS_CATALOG"); v != "" {
		cfg.Catalog = v
	}
	if v := os.Getenv("LOGOS_SCHEMA"); v != "" {
		cfg.Schema = v
	}
	if v := os.Getenv("LOGOS_LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	if v := os.Getenv("LOGOS_AUTH_TYPE"); v != "" {
		cfg.Auth.Type = v
	}
	if v := os.Getenv("LOGOS_AUTH_OAUTH_ISSUER"); v != "" {
		cfg.Auth.OAuthIssuer = v
	}
	if v := os.Getenv("LOGOS_AUTH_OAUTH_AUDIENCE"); v != "" {
		cfg.Auth.OAuthAudience = v
	}
}
