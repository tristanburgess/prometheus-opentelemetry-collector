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
	"context"
	"testing"

	prombridge "github.com/prometheus/opentelemetry-collector-bridge"
	"go.opentelemetry.io/collector/consumer/consumertest"
	"go.opentelemetry.io/collector/receiver/receivertest"
)

func TestNewFactory(t *testing.T) {
	t.Parallel()

	factory := NewFactory()
	if factory == nil {
		t.Fatal("NewFactory() returned nil")
	}
}

func TestFactory_CreateMetrics(t *testing.T) {
	t.Parallel()

	factory := NewFactory()
	cfg := factory.CreateDefaultConfig().(*prombridge.ReceiverConfig)

	cfg.ExporterConfig = map[string]interface{}{
		"data_source_name": "exporter:secret@tcp(127.0.0.1:3306)/",
	}

	settings := receivertest.NewNopSettings(receiverType)
	consumer := new(consumertest.MetricsSink)

	recv, err := factory.CreateMetrics(context.Background(), settings, cfg, consumer)
	if err != nil {
		t.Fatalf("CreateMetrics() error = %v", err)
	}
	if recv == nil {
		t.Fatal("CreateMetrics() returned nil receiver")
	}
}

func TestFactory_CreateMetrics_InvalidConfigRejected(t *testing.T) {
	t.Parallel()

	factory := NewFactory()
	cfg := factory.CreateDefaultConfig().(*prombridge.ReceiverConfig)

	// data_source_name is required; omitting it must fail validation.
	cfg.ExporterConfig = map[string]interface{}{
		"metric_prefix": "mysql",
	}

	settings := receivertest.NewNopSettings(receiverType)
	consumer := new(consumertest.MetricsSink)

	if _, err := factory.CreateMetrics(context.Background(), settings, cfg, consumer); err == nil {
		t.Fatal("CreateMetrics() expected error for missing data_source_name, got nil")
	}
}
