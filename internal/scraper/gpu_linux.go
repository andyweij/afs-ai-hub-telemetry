//go:build linux

package scraper

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// GetGPUStats 會根據作業系統自動選擇對應的抓取邏輯
func GetGPUStats() (float64, float64, float64, error) {
	// 1. 優先嘗試 AMD (amdgpu)
	usage, total, used, err := GetAmdGPU()
	if err == nil {
		return usage, total, used, nil
	}

	// 2. 失敗則嘗試 NVIDIA (nvidia-smi)
	return GetNvidiaGPU()
}

// GetNvidiaGPU 透過執行 nvidia-smi 抓取第一張 GPU 的狀態
func GetNvidiaGPU() (gpuUsagePercent float64, vramTotalGB float64, vramUsedGB float64, err error) {
	// 組合指令：只要求輸出 使用率、總顯存、已用顯存，並指定為 csv 格式且不帶單位
	// 相當於在 Linux 終端機輸入: nvidia-smi --query-gpu=utilization.gpu,memory.total,memory.used --format=csv,noheader,nounits
	cmd := exec.Command("nvidia-smi", "--query-gpu=utilization.gpu,memory.total,memory.used", "--format=csv,noheader,nounits")

	output, err := cmd.Output()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("執行 nvidia-smi 失敗 (可能未安裝驅動): %v", err)
	}

	// 解析輸出 (格式大約會是: "85, 24576, 12000")
	resultStr := strings.TrimSpace(string(output))
	parts := strings.Split(resultStr, ",")
	if len(parts) >= 3 {
		// 1. GPU 使用率 (%)
		usageRaw := strings.TrimSpace(parts[0])
		gpuUsagePercent, _ = strconv.ParseFloat(usageRaw, 64)

		// 2. VRAM 轉換 (nvidia-smi 預設輸出是 MB，我們轉成 GB)
		totalRaw := strings.TrimSpace(parts[1])
		totalMB, _ := strconv.ParseFloat(totalRaw, 64)
		vramTotalGB = totalMB / 1024.0

		// 3. VRAM 已使用
		usedRaw := strings.TrimSpace(parts[2])
		usedMB, _ := strconv.ParseFloat(usedRaw, 64)
		vramUsedGB = usedMB / 1024.0
	}

	return gpuUsagePercent, vramTotalGB, vramUsedGB, nil
}

// GetAmdGPU 透過執行 rocm-smi 抓取 AMD GPU 資訊
func GetAmdGPU() (gpuUsagePercent float64, vramTotalGB float64, vramUsedGB float64, err error) {
	// 組合指令：只要求輸出 使用率、總顯存、已用顯存，並指定為 csv 格式且不帶單位
	// 相當於在 Linux 終端機輸入: rocm-smi --query-gpu=utilization.gpu,memory.total,memory.used --format=csv,noheader,nounits
	cmd := exec.Command("rocm-smi", "--query-gpu=utilization.gpu,memory.total,memory.used", "--format=csv,noheader,nounits")

	output, err := cmd.Output()
	if err != nil {
		return 0, 0, 0, fmt.Errorf("執行 rocm-smi 失敗 (可能未安裝 ROCm): %v", err)
	}

	// 解析輸出 (格式大約會是: "85, 24576, 12000")
	resultStr := strings.TrimSpace(string(output))
	parts := strings.Split(resultStr, ",")
	if len(parts) >= 3 {
		// 1. GPU 使用率 (%)
		usageRaw := strings.TrimSpace(parts[0])
		gpuUsagePercent, _ = strconv.ParseFloat(usageRaw, 64)

		// 2. VRAM 轉換 (rocm-smi 預設輸出是 MB，我們轉成 GB)
		totalRaw := strings.TrimSpace(parts[1])
		totalMB, _ := strconv.ParseFloat(totalRaw, 64)
		vramTotalGB = totalMB / 1024.0

		// 3. VRAM 已使用
		usedRaw := strings.TrimSpace(parts[2])
		usedMB, _ := strconv.ParseFloat(usedRaw, 64)
		vramUsedGB = usedMB / 1024.0
	}

	return gpuUsagePercent, vramTotalGB, vramUsedGB, nil
}
