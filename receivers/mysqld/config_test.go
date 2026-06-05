// Copyright 2020 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mysqld

import (
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/prometheus/mysqld_exporter/config"
	"github.com/stretchr/testify/require"
)

func TestSnakeCase(t *testing.T) {
	t.Parallel()

	cases := []struct {
		input string
		want  string
	}{
		{"DataSourceName", "data_source_name"},
		{"EnabledScrapers", "enabled_scrapers"},
		{"MetricPrefix", "metric_prefix"},
		{"EnableLockWaitTimeout", "enable_lock_wait_timeout"},
		{"LockWaitTimeout", "lock_wait_timeout"},
		{"SlowLogFilter", "slow_log_filter"},
		{"TimeoutOffset", "timeout_offset"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			got := snakeCase(tc.input)
			if got != tc.want {
				t.Fatalf("snakeCase(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestComponentDefaultsKeysMirrorConfig(t *testing.T) {
	t.Parallel()

	want := []string{
		"data_source_name", "enabled_scrapers", "metric_prefix",
		"enable_lock_wait_timeout", "lock_wait_timeout", "slow_log_filter",
		"timeout_offset",
	}
	got := slices.Sorted(maps.Keys(componentDefaults()))
	slices.Sort(want)
	require.Equal(t, want, got)
}

func TestComponentDefaultsExcludesInternalFields(t *testing.T) {
	t.Parallel()

	defaults := componentDefaults()
	for field := range internalFields {
		require.NotContains(t, defaults, snakeCase(field))
	}
}

func TestDecodeConfig_DefaultsMatchDefaultConfig(t *testing.T) {
	t.Parallel()

	want := defaultConfig()

	got, err := configDecoder{}.DecodeConfig(componentDefaults())
	if err != nil {
		t.Fatalf("DecodeConfig(componentDefaults()) error = %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecodeConfig(componentDefaults()) = %#v, want %#v", got, want)
	}
}

func TestDecodeConfig_FullRoundTrip(t *testing.T) {
	t.Parallel()

	raw := map[string]interface{}{
		"data_source_name":         "exporter:secret@tcp(db:3306)/",
		"enabled_scrapers":         []string{"global_status", "global_variables"},
		"metric_prefix":            "mariadb",
		"enable_lock_wait_timeout": false,
		"lock_wait_timeout":        5,
		"slow_log_filter":          true,
		"timeout_offset":           0.5,
	}

	result, err := configDecoder{}.DecodeConfig(raw)
	if err != nil {
		t.Fatalf("DecodeConfig() error = %v", err)
	}

	cfg, ok := result.(*config.Config)
	if !ok {
		t.Fatalf("DecodeConfig() returned unexpected type %T", result)
	}

	if cfg.DataSourceName != "exporter:secret@tcp(db:3306)/" {
		t.Errorf("DataSourceName = %q", cfg.DataSourceName)
	}
	if !reflect.DeepEqual(cfg.EnabledScrapers, []string{"global_status", "global_variables"}) {
		t.Errorf("EnabledScrapers = %v", cfg.EnabledScrapers)
	}
	if cfg.MetricPrefix != "mariadb" {
		t.Errorf("MetricPrefix = %q, want mariadb", cfg.MetricPrefix)
	}
	if cfg.EnableLockWaitTimeout {
		t.Errorf("EnableLockWaitTimeout = true, want false")
	}
	if cfg.LockWaitTimeout != 5 {
		t.Errorf("LockWaitTimeout = %d, want 5", cfg.LockWaitTimeout)
	}
	if !cfg.SlowLogFilter {
		t.Errorf("SlowLogFilter = false, want true")
	}
	if cfg.TimeoutOffset != 0.5 {
		t.Errorf("TimeoutOffset = %v, want 0.5", cfg.TimeoutOffset)
	}
}

func TestDecodeConfig_PartialOverrideKeepsDefaults(t *testing.T) {
	t.Parallel()

	raw := map[string]interface{}{
		"data_source_name": "exporter:secret@tcp(db:3306)/",
		"metric_prefix":    "mariadb",
	}

	result, err := configDecoder{}.DecodeConfig(raw)
	if err != nil {
		t.Fatalf("DecodeConfig() error = %v", err)
	}

	cfg := result.(*config.Config)
	if cfg.MetricPrefix != "mariadb" {
		t.Fatalf("MetricPrefix = %q, want mariadb", cfg.MetricPrefix)
	}
	if cfg.EnableLockWaitTimeout != config.DefaultEnableLockWaitTimeout {
		t.Fatalf("EnableLockWaitTimeout = %v, want default %v", cfg.EnableLockWaitTimeout, config.DefaultEnableLockWaitTimeout)
	}
	if cfg.LockWaitTimeout != config.DefaultLockWaitTimeout {
		t.Fatalf("LockWaitTimeout = %v, want default %v", cfg.LockWaitTimeout, config.DefaultLockWaitTimeout)
	}
	if cfg.TimeoutOffset != config.DefaultTimeoutOffset {
		t.Fatalf("TimeoutOffset = %v, want default %v", cfg.TimeoutOffset, config.DefaultTimeoutOffset)
	}
}

func TestDecodeConfig_UnknownKey(t *testing.T) {
	t.Parallel()

	raw := map[string]interface{}{
		"unknown_key": "value",
	}

	_, err := configDecoder{}.DecodeConfig(raw)
	if err == nil {
		t.Fatal("DecodeConfig() expected error for unknown key, got nil")
	}
}

func TestDecodeConfig_RejectsInternalFields(t *testing.T) {
	t.Parallel()

	cases := []string{"sections", "last_reload_successful", "last_reload_time"}
	for _, key := range cases {
		key := key
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			_, err := configDecoder{}.DecodeConfig(map[string]interface{}{key: nil})
			if err == nil {
				t.Fatalf("DecodeConfig() expected error for internal key %q, got nil", key)
			}
		})
	}
}
