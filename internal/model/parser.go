package model

import (
	"bufio"
	"strconv"
	"strings"
)

// ParseMetrics 接收純文字並轉換為統一的 ModelMetrics
func ParseMetrics(metricsText string, engineType string) ModelMetrics {
	metrics := ModelMetrics{
		Engine: engineType,
	}

	scanner := bufio.NewScanner(strings.NewReader(metricsText))

	for scanner.Scan() {
		line := scanner.Text()

		// 略過空行或註解
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}

		// 處理 vLLM 特有的 Labels，例如: vllm:num_requests_running{model_name="xxx"}
		// 我們只取 "{" 前面的部分
		rawKey := parts[0]
		cleanKey := strings.Split(rawKey, "{")[0]

		valueStr := parts[1]
		value, err := strconv.ParseFloat(valueStr, 64)
		if err != nil {
			continue
		}

		// 根據過濾乾淨的 Key 進行歸一化 (Normalization)
		switch cleanKey {

		// --- llama.cpp 的指標 ---
		case "llamacpp:predicted_tokens_seconds":
			metrics.TPS = value
		case "llamacpp:requests_processing":
			metrics.RequestsProcessing = int(value)
		case "llamacpp:requests_deferred":
			metrics.RequestsQueued = int(value)

		// 🌟 新增：捕捉 llama.cpp 的累積 Token 數
		// 通常我們監控的是「生成出的字數」，所以對應到 tokens_predicted_total
		case "llamacpp:tokens_predicted_total":
			metrics.TotalTokensCounter = value

		// --- vLLM 的指標 ---
		case "vllm:num_requests_running":
			metrics.RequestsProcessing = int(value)
		case "vllm:num_requests_waiting":
			metrics.RequestsQueued = int(value)
		case "vllm:generation_tokens_total":
			metrics.TotalTokensCounter = value
		}
	}

	return metrics
}
