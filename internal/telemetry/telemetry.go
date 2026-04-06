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

// Package telemetry provides structured logging and basic metrics for LOGOS.
package telemetry

import (
	"log/slog"
	"os"
	"strings"
	"sync/atomic"
)

// InitLogger configures the default slog logger with structured JSON output
// at the given level (debug, info, warn, error). Unknown levels default to info.
func InitLogger(level string) {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn", "warning":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: lvl,
	})
	slog.SetDefault(slog.New(handler))
}

// Metrics holds simple atomic counters for server-wide telemetry.
type Metrics struct {
	QueriesTotal  atomic.Int64
	EntitiesTotal atomic.Int64
	ErrorsTotal   atomic.Int64
	BytesIngested atomic.Int64
}

// NewMetrics returns an initialised Metrics instance (all counters at zero).
func NewMetrics() *Metrics {
	return &Metrics{}
}

// IncQueries atomically increments the query counter by one.
func (m *Metrics) IncQueries() {
	m.QueriesTotal.Add(1)
}

// IncEntities atomically increments the entity counter by delta.
func (m *Metrics) IncEntities(delta int64) {
	m.EntitiesTotal.Add(delta)
}

// IncErrors atomically increments the error counter by one.
func (m *Metrics) IncErrors() {
	m.ErrorsTotal.Add(1)
}

// AddBytes atomically adds n to the bytes-ingested counter.
func (m *Metrics) AddBytes(n int64) {
	m.BytesIngested.Add(n)
}

// Snapshot returns current counter values as a map suitable for logging or
// serialisation.
func (m *Metrics) Snapshot() map[string]int64 {
	return map[string]int64{
		"queries_total":  m.QueriesTotal.Load(),
		"entities_total": m.EntitiesTotal.Load(),
		"errors_total":   m.ErrorsTotal.Load(),
		"bytes_ingested": m.BytesIngested.Load(),
	}
}
