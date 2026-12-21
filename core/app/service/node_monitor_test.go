package service

import (
	"testing"
	"time"

	"github.com/qq563778000-lgtm/zhi-ops/core/app/dto"
	"github.com/qq563778000-lgtm/zhi-ops/core/app/model"
)

func TestSummarizeDiskUsageDeduplicatesDevices(t *testing.T) {
	dash := &agentDashboardSnapshot{
		DiskData: []struct {
			Path        string  `json:"path"`
			Device      string  `json:"device"`
			Total       uint64  `json:"total"`
			Used        uint64  `json:"used"`
			UsedPercent float64 `json:"usedPercent"`
		}{
			{Path: "/", Device: "/dev/vda1", Total: 1000, Used: 400},
			{Path: "/var/lib/docker", Device: "/dev/vda1", Total: 1000, Used: 400},
			{Path: "/data", Device: "/dev/vdb1", Total: 3000, Used: 600},
		},
	}
	total, used, pct := summarizeDiskUsage(dash)
	if total != 4000 || used != 1000 || pct != 25 {
		t.Fatalf("got (%d, %d, %.2f), want (4000, 1000, 25.00)", total, used, pct)
	}
}

func TestSanitizeMonitorConfigClampsBounds(t *testing.T) {
	cfg := sanitizeMonitorConfig(dto.NodeMonitorConfig{
		Enabled:          true,
		IntervalSec:      5,
		RetentionDays:    365,
		OfflineFailCount: 0,
		CPUThreshold:     150,
		MemoryThreshold:  85,
		DiskThreshold:    -10,
		CooldownMinutes:  0,
	})
	if cfg.IntervalSec != 30 || cfg.RetentionDays != 90 || cfg.OfflineFailCount != 1 {
		t.Fatalf("unexpected interval/retention/failcount: %+v", cfg)
	}
	if cfg.CPUThreshold != 90 || cfg.MemoryThreshold != 85 || cfg.DiskThreshold != 90 || cfg.CooldownMinutes != 15 {
		t.Fatalf("unexpected thresholds/cooldown: %+v", cfg)
	}
}

func TestAggregateMetricHistoryBucketsHealthySamples(t *testing.T) {
	base := time.Date(2026, 12, 21, 10, 0, 0, 0, time.Local)
	rows := []model.NodeMetric{
		{NodeName: "local", Status: "Healthy", CPUUsedPercent: 20, MemoryUsedPercent: 40, DiskUsedPercent: 50, Load1: 1.0, LatencyMs: 10, SampledAt: base.Add(5 * time.Second)},
		{NodeName: "node-1", Status: "Healthy", CPUUsedPercent: 40, MemoryUsedPercent: 60, DiskUsedPercent: 70, Load1: 3.0, LatencyMs: 30, SampledAt: base.Add(15 * time.Second)},
		{NodeName: "node-2", Status: "Unhealthy", CPUUsedPercent: 0, MemoryUsedPercent: 0, DiskUsedPercent: 0, SampledAt: base.Add(20 * time.Second)},
		{NodeName: "local", Status: "Healthy", CPUUsedPercent: 50, MemoryUsedPercent: 50, DiskUsedPercent: 60, Load1: 2.0, LatencyMs: 12, SampledAt: base.Add(65 * time.Second)},
	}
	points := aggregateMetricHistory(rows, 1)
	if len(points) != 2 {
		t.Fatalf("expected 2 bucketed points, got %d (%+v)", len(points), points)
	}
	if points[0].CPUUsedPercent != 30 || points[0].MemoryUsedPercent != 50 || points[0].DiskUsedPercent != 60 || points[0].LatencyMs != 20 {
		t.Fatalf("unexpected first bucket avg: %+v", points[0])
	}
}
