package linux

import (
	"strings"
	"testing"
)

func TestParseCPUInfo(t *testing.T) {
	sample := `processor	: 0
vendor_id	: GenuineIntel
cpu family	: 6
model		: 186
model name	: 13th Gen Intel(R) Core(TM) i5-13420H
physical id	: 0
core id		: 0
cpu cores	: 8

processor	: 1
vendor_id	: GenuineIntel
cpu family	: 6
model		: 186
model name	: 13th Gen Intel(R) Core(TM) i5-13420H
physical id	: 0
core id		: 1
cpu cores	: 8
`
	info, err := parseCPUInfo(strings.NewReader(sample))
	if err != nil {
		t.Fatalf("parseCPUInfo 실패: %v", err)
	}

	if info.Model != "13th Gen Intel(R) Core(TM) i5-13420H" {
		t.Errorf("Model = %q, want %q", info.Model, "13th Gen Intel(R) Core(TM) i5-13420H")
	}
	if info.Cores != 2 {
		t.Errorf("Cores = %d, want 2", info.Cores)
	}
	if info.Threads != 2 {
		t.Errorf("Threads = %d, want 2", info.Threads)
	}
}

func TestParseCPUInfo_FallbackCores(t *testing.T) {
	// core id가 없는 가상화 환경 샘플
	sample := `processor	: 0
model name	: QEMU Virtual CPU version 2.5+
cpu cores	: 4

processor	: 1
model name	: QEMU Virtual CPU version 2.5+
cpu cores	: 4
`
	info, err := parseCPUInfo(strings.NewReader(sample))
	if err != nil {
		t.Fatalf("parseCPUInfo 실패: %v", err)
	}

	if info.Cores != 4 {
		t.Errorf("Cores fallback = %d, want 4", info.Cores)
	}
	if info.Threads != 2 {
		t.Errorf("Threads = %d, want 2", info.Threads)
	}
}

func TestParseMemInfo_WithAvailable(t *testing.T) {
	sample := `MemTotal:       32474056 kB
MemFree:        20123456 kB
MemAvailable:   26288640 kB
Buffers:          123456 kB
Cached:          6000000 kB
`
	info, err := parseMemInfo(strings.NewReader(sample))
	if err != nil {
		t.Fatalf("parseMemInfo 실패: %v", err)
	}

	// 32474056 / 1024 / 1024 ~= 30.97 GB
	if info.TotalGB < 30.9 || info.TotalGB > 31.0 {
		t.Errorf("TotalGB = %f, want ~30.97", info.TotalGB)
	}
	// 26288640 / 1024 / 1024 = 25.07 GB
	if info.AvailableGB < 25.0 || info.AvailableGB > 25.1 {
		t.Errorf("AvailableGB = %f, want ~25.07", info.AvailableGB)
	}
	if info.UsedPercent <= 0 || info.UsedPercent >= 100 {
		t.Errorf("UsedPercent out of range: %f", info.UsedPercent)
	}
}

func TestParseMemInfo_FallbackWithoutAvailable(t *testing.T) {
	// MemAvailable이 없는 구형 커널 샘플
	sample := `MemTotal:       16384000 kB
MemFree:         4096000 kB
Buffers:         1024000 kB
Cached:          3072000 kB
`
	info, err := parseMemInfo(strings.NewReader(sample))
	if err != nil {
		t.Fatalf("parseMemInfo 실패: %v", err)
	}

	// AvailableGB = (4096000 + 1024000 + 3072000) / 1024 / 1024 = 8192000 / 1048576 = 7.8125 GB
	wantAvailable := float64(8192000) / 1024 / 1024
	if info.AvailableGB != wantAvailable {
		t.Errorf("AvailableGB = %f, want %f", info.AvailableGB, wantAvailable)
	}
}
