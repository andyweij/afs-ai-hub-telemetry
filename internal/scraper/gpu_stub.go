//go:build !windows && !linux

package scraper

import "fmt"

func GetGPUStats() (float64, float64, float64, error) {
	return 0, 0, 0, fmt.Errorf("此作業系統不支援 GPU 監控")
}
