package scraper

import (
	"afs-ai-hub-telemetry/internal/model"
	"fmt"

	"github.com/shirou/gopsutil/v3/mem"
)

// GetSystemRAM 抓取系統實體記憶體資訊
func GetSystemRAM() (model.SystemMetrics, error) {
	var sysMetrics model.SystemMetrics

	// mem.VirtualMemory() 會自動判斷底層是 Linux 還是 Windows 並呼叫對應的 API
	v, err := mem.VirtualMemory()
	if err != nil {
		return sysMetrics, fmt.Errorf("取得記憶體資訊失敗: %v", err)
	}

	// 單位轉換：gopsutil 回傳的是 Bytes，我們除以 1024^3 轉成 GB
	const GB = 1024 * 1024 * 1024

	sysMetrics.RAMTotalGB = float64(v.Total) / GB
	sysMetrics.RAMUsedGB = float64(v.Used) / GB
	sysMetrics.RAMUsagePercent = v.UsedPercent

	return sysMetrics, nil
}
