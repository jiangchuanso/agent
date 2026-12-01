package monitor

import (
	"context"
	"runtime"
	"time"

	"github.com/nezhahq/agent/model"
	"github.com/nezhahq/agent/pkg/monitor/cpu"
	"github.com/nezhahq/agent/pkg/monitor/disk"
)

func GetHost(config *model.AgentConfig) *model.Host {
	var result model.Host

	printf("DIAG: GetHost enter")
	var cpuType string
	printf("DIAG: GetHost hostInfoProbe start")
	hostInfo, err := hostInfoProbe()
	printf("DIAG: GetHost hostInfoProbe done err=%v", err)
	if err != nil {
		printf("host.Info error: %v", err)
	} else {
		if hostInfo.VirtualizationRole == "guest" {
			cpuType = "Virtual"
			result.Virtualization = hostInfo.VirtualizationSystem
		} else {
			cpuType = "Physical"
		}
		result.Platform = hostInfo.Platform
		result.PlatformVersion = hostInfo.PlatformVersion
		result.Arch = hostInfo.KernelArch
		result.BootTime = hostInfo.BootTime
		metricLock.Lock()
		cachedBootTime = time.Unix(int64(hostInfo.BootTime), 0)
		metricLock.Unlock()
	}

	cpuContext := context.WithValue(context.Background(), cpu.CPUHostKey, cpuType)
	printf("DIAG: GetHost cpuHostProbe start")
	result.CPU = tryHost(cpuContext, CPU, cpuHostProbe)
	printf("DIAG: GetHost cpuHostProbe done")
	if config != nil && config.GPU {
		printf("DIAG: GetHost gpuHostProbe start")
		result.GPU = tryHost(context.Background(), GPU, gpuHostProbe)
		printf("DIAG: GetHost gpuHostProbe done")
	}
	printf("DIAG: GetHost diskHostProbe start")
	result.DiskTotal = getDiskTotal(config)
	printf("DIAG: GetHost diskHostProbe done total=%d", result.DiskTotal)

	printf("DIAG: GetHost virtualMemoryProbe start")
	virtualMemory, err := virtualMemoryProbe()
	printf("DIAG: GetHost virtualMemoryProbe done err=%v", err)
	if err != nil {
		printf("mem.VirtualMemory error: %v", err)
	} else {
		result.MemTotal = virtualMemory.Total
		if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
			result.SwapTotal = virtualMemory.SwapTotal
		}
	}

	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		printf("DIAG: GetHost swapMemoryProbe start")
		swapMemory, err := swapMemoryProbe()
		printf("DIAG: GetHost swapMemoryProbe done err=%v", err)
		if err != nil {
			printf("mem.SwapMemory error: %v", err)
		} else {
			result.SwapTotal = swapMemory.Total
		}
	}

	printf("DIAG: GetHost return")
	result.Version = Version
	return &result
}

func getDiskTotal(config *model.AgentConfig) uint64 {
	var allowlist []string
	if config != nil {
		allowlist = config.HardDrivePartitionAllowlist
	}
	ctx := context.WithValue(context.Background(), disk.DiskKey, allowlist)
	total, _ := diskHostProbe(ctx)
	return total
}
