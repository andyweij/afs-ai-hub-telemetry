//go:build windows

package scraper

import (
	"github.com/StackExchange/wmi"
)

// 用於抓取總量 (Static)
type Win32_VideoController struct {
	Name       string
	AdapterRAM uint32
}

// 用於抓取已用顯存 (Dynamic)
type GPUAdapterMemory struct {
	DedicatedUsage uint64
}

// 用於抓取核心使用率 (Dynamic)
type GPUEngine struct {
	UtilizationPercentage uint64
}
type GPUAdapterMemoryExpanded struct {
	DedicatedUsage uint64
	SharedUsage    uint64
	TotalCommitted uint64 // 這是關鍵：總共允許提交的顯存上限
}

func GetGPUStats() (gpuUsagePercent float64, vramTotalGB float64, vramUsedGB float64, err error) {
	// 1. 抓取顯存動態數據
	var memUsage []GPUAdapterMemoryExpanded
	err = wmi.Query("SELECT DedicatedUsage, SharedUsage, TotalCommitted FROM Win32_PerfFormattedData_GPUPerformanceCounters_GPUAdapterMemory WHERE Name LIKE '%phys_0%'", &memUsage)

	if err == nil && len(memUsage) > 0 {
		var totalUsedBytes uint64
		var totalBudgetBytes uint64

		for _, m := range memUsage {
			totalUsedBytes += (m.DedicatedUsage + m.SharedUsage)
			// 取所有節點中最大的 TotalCommitted 作為總量
			if m.TotalCommitted > totalBudgetBytes {
				totalBudgetBytes = m.TotalCommitted
			}
		}

		vramUsedGB = float64(totalUsedBytes) / (1024 * 1024 * 1024)
		vramTotalGB = float64(totalBudgetBytes) / (1024 * 1024 * 1024)

		// 如果 TotalCommitted 抓不到，再回頭用 System RAM 當作保險
		if vramTotalGB == 0 {
			// 這裡可以呼叫 GetSystemRAM 的結果來當作 Total
		}
	}

	// 3. 抓取「核心使用率」：必須加總所有處理程序的 Compute 負載
	var engineUsage []GPUEngine
	// LLM 運算主要發生在 Compute 引擎，將所有進程的百分比相加得到總負載
	err = wmi.Query("SELECT UtilizationPercentage FROM Win32_PerfFormattedData_GPUPerformanceCounters_GPUEngine WHERE Name LIKE '%engtype_Compute%'", &engineUsage)
	if err == nil {
		var totalPercent uint64
		for _, e := range engineUsage {
			totalPercent += e.UtilizationPercentage
		}
		gpuUsagePercent = float64(totalPercent)

		// 防止數值超過 100% (有時計數器會異常波動)
		if gpuUsagePercent > 100 {
			gpuUsagePercent = 100
		}
	}

	return gpuUsagePercent, vramTotalGB, vramUsedGB, nil
}
