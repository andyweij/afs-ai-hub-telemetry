package scraper

import (
	"fmt"
	"io"
	"net/http"
	"time"

	// 匯入我們自己寫的 model package (請確保模組名稱與您的 go.mod 一致)
	"afs-ai-hub-telemetry/internal/model"
)

// ScrapeMetrics 發送 HTTP GET 請求，並回傳解析好的 ModelMetrics 物件
func ScrapeMetrics(targetURL string, engineType string) (model.ModelMetrics, error) {
	// 1. 建立一個帶有 Timeout 的 HTTP Client (非常重要！)
	client := http.Client{
		Timeout: 2 * time.Second,
	}

	// 2. 發送 GET 請求
	resp, err := client.Get(targetURL)
	if err != nil {
		return model.ModelMetrics{}, fmt.Errorf("HTTP 連線失敗: %v", err)
	}
	// 確保在函數結束時關閉 Body，釋放系統連線資源
	defer resp.Body.Close()

	// 3. 檢查 HTTP 狀態碼是否為 200 OK
	if resp.StatusCode != http.StatusOK {
		return model.ModelMetrics{}, fmt.Errorf("伺服器回傳異常狀態碼: %d", resp.StatusCode)
	}

	// 4. 讀取回應的全部內容 (Prometheus 純文字格式)
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return model.ModelMetrics{}, fmt.Errorf("讀取 Body 內容失敗: %v", err)
	}

	// 5. 將 []byte 轉換為字串，並呼叫我們之前寫好的 Parser
	metricsText := string(bodyBytes)
	metrics := model.ParseMetrics(metricsText, engineType)

	return metrics, nil
}
