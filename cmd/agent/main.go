package main

import (
	"afs-ai-hub-telemetry/internal/scraper"
	"fmt"
	"time"
)

func main() {
	fmt.Println("啟動 AFS AI Hub Telemetry Agent (測試 vLLM 模式)...")

	// 確保這個 Port 是您 vLLM docker 容器映射到宿主機的 Port (通常預設是 8000)
	targetURL := "http://localhost:8000/metrics"

	// 🌟 關鍵修改 1：把 "llama-cpp" 改成 "vllm"
	engineType := "vllm"

	// 1. 單次測試抓取
	fmt.Printf("嘗試從 %s 抓取資料...\n", targetURL)
	metrics, err := scraper.ScrapeMetrics(targetURL, engineType)
	if err != nil {
		fmt.Println("❌ 抓取失敗:", err)
	} else {
		// 🌟 關鍵修改 2：vLLM 沒有直接的 TPS，我們印出 TotalTokensCounter 來看解析有沒有成功
		fmt.Printf("✅ 抓取成功！累積 Tokens: %.2f, 處理中請求: %d\n", metrics.TotalTokensCounter, metrics.RequestsProcessing)
	}

	// 2. 啟動背景定時收集
	go startCollectingMetrics(targetURL, engineType)

	// 卡住主執行緒，讓程式持續運行
	select {}
}

type ModelTracker struct {
	LastTokens float64
	LastTime   time.Time
}

func startCollectingMetrics(url string, engine string) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	tracker := make(map[string]*ModelTracker)
	for {
		<-ticker.C
		now := time.Now()

		// ------------------------------------------------
		// 1. 抓取硬體資訊 (RAM & GPU) - 這裡變得超級簡潔！
		// ------------------------------------------------
		sysMetrics, _ := scraper.GetSystemRAM()

		// 🌟 呼叫統一入口，自動適配 Win/Linux 與 AMD/NVIDIA
		gpuUsage, vramTotal, vramUsed, errGPU := scraper.GetGPUStats()

		if errGPU == nil {
			sysMetrics.GPUUsagePercent = gpuUsage
			sysMetrics.VRAMTotalGB = vramTotal
			sysMetrics.VRAMUsedGB = vramUsed
			sysMetrics.GPUType = "active"
		} else {
			sysMetrics.GPUType = "none"
		}

		// ------------------------------------------------
		// 2. 抓取模型資訊 (原本的邏輯)
		// ------------------------------------------------
		metrics, err := scraper.ScrapeMetrics(url, engine)
		if err == nil && engine == "vllm" {
			if lastState, exists := tracker[url]; exists {
				deltaTokens := metrics.TotalTokensCounter - lastState.LastTokens
				deltaTime := now.Sub(lastState.LastTime).Seconds()
				if deltaTime > 0 && deltaTokens > 0 {
					metrics.TPS = deltaTokens / deltaTime
				} else {
					metrics.TPS = 0
				}
			} else {
				metrics.TPS = 0
			}
			tracker[url] = &ModelTracker{
				LastTokens: metrics.TotalTokensCounter,
				LastTime:   now,
			}
		}

		// ------------------------------------------------
		// 3. 完美結合：印出系統狀態大盤
		// ------------------------------------------------
		fmt.Printf("\n[系統狀態] RAM: %.1f/%.1f GB (%.1f%%) | GPU: %.1f%%, VRAM: %.1f/%.1f GB\n",
			sysMetrics.RAMUsedGB, sysMetrics.RAMTotalGB, sysMetrics.RAMUsagePercent,
			sysMetrics.GPUUsagePercent, sysMetrics.VRAMUsedGB, sysMetrics.VRAMTotalGB)

		if err == nil {
			fmt.Printf("[模型推論] 累積 Tokens: %.0f | TPS: %6.2f | 排隊請求: %d\n",
				metrics.TotalTokensCounter, metrics.TPS, metrics.RequestsQueued)
		}
	}
}
