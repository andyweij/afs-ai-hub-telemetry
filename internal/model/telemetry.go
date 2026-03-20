package model

// TelemetryPayload 是準備透過 WebSocket 傳給前端的最終大物件
type TelemetryPayload struct {
	Timestamp int64          `json:"timestamp"` // 抓取時間 (Unix Time)
	System    SystemMetrics  `json:"system"`    // 系統與硬體指標
	Models    []ModelMetrics `json:"models"`    // 各個 LLM 模型的指標陣列
}

// SystemMetrics 定義整台機器的硬體狀態
type SystemMetrics struct {
	CPUUsagePercent float64 `json:"cpu_usage_percent"`
	RAMTotalGB      float64 `json:"ram_total_gb"`
	RAMUsedGB       float64 `json:"ram_used_gb"`
	RAMUsagePercent float64 `json:"ram_usage_percent"`
	GPUType         string  `json:"gpu_type"` // "amd" 或 "nvidia" 等
	GPUUsagePercent float64 `json:"gpu_usage_percent"`
	VRAMTotalGB     float64 `json:"vram_total_gb"`
	VRAMUsedGB      float64 `json:"vram_used_gb"`
}

// ModelMetrics 定義單一 LLM 模型的推論狀態
type ModelMetrics struct {
	Alias   string `json:"alias"`
	Engine  string `json:"engine"`
	Runtime string `json:"runtime"`
	Port    int    `json:"port"`
	Status  string `json:"status"`

	TPS                float64 `json:"tps"`
	RequestsProcessing int     `json:"requests_processing"`
	RequestsQueued     int     `json:"requests_queued"`

	ContainerCPUPercent float64 `json:"container_cpu_percent,omitempty"`
	ContainerRAMUsedGB  float64 `json:"container_ram_used_gb,omitempty"`

	// 補上這個暫存欄位，用來算 vLLM 的差值
	TotalTokensCounter float64 `json:"-"`
}
