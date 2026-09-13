package linux

import (
	"bufio"
	"io"
	"strconv"
	"strings"

	"wkqcosoft.com/m/model"
)

// parseCPUInfo는 /proc/cpuinfo 형식의 입력을 파싱합니다
func parseCPUInfo(r io.Reader) (*model.CPUInfo, error) {
	cpuInfo := &model.CPUInfo{}
	scanner := bufio.NewScanner(r)

	coreMap := make(map[string]bool)
	threadCount := 0
	coresFallback := 0
	var currentPhysicalID, currentCoreID string

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if currentPhysicalID != "" && currentCoreID != "" {
				coreMap[currentPhysicalID+":"+currentCoreID] = true
			}
			continue
		}

		parts := strings.Split(line, ":")
		if len(parts) < 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "model name":
			if cpuInfo.Model == "" {
				cpuInfo.Model = value
			}
		case "physical id":
			currentPhysicalID = value
		case "core id":
			currentCoreID = value
		case "processor":
			threadCount++
		case "cpu cores":
			if n, err := strconv.Atoi(value); err == nil && coresFallback == 0 {
				coresFallback = n
			}
		}
	}

	if currentPhysicalID != "" && currentCoreID != "" {
		coreMap[currentPhysicalID+":"+currentCoreID] = true
	}

	cpuInfo.Cores = len(coreMap)
	if cpuInfo.Cores == 0 {
		cpuInfo.Cores = coresFallback
	}
	if cpuInfo.Cores == 0 {
		cpuInfo.Cores = 1
	}

	cpuInfo.Threads = threadCount
	return cpuInfo, nil
}

// parseMemInfo는 /proc/meminfo 형식의 입력을 파싱합니다
func parseMemInfo(r io.Reader) (*model.MemoryInfo, error) {
	var total, available, free, buffers, cached uint64
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		val, _ := strconv.ParseUint(fields[1], 10, 64)

		switch key {
		case "MemTotal":
			total = val
		case "MemAvailable":
			available = val
		case "MemFree":
			free = val
		case "Buffers":
			buffers = val
		case "Cached":
			cached = val
		}
	}

	memInfo := &model.MemoryInfo{
		TotalGB: float64(total) / 1024 / 1024,
	}
	if available > 0 {
		memInfo.AvailableGB = float64(available) / 1024 / 1024
	} else {
		memInfo.AvailableGB = float64(free+buffers+cached) / 1024 / 1024
	}
	memInfo.UsedGB = memInfo.TotalGB - memInfo.AvailableGB
	if memInfo.TotalGB > 0 {
		memInfo.UsedPercent = (memInfo.UsedGB / memInfo.TotalGB) * 100
	}

	return memInfo, nil
}
