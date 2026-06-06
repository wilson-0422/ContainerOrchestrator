package models

import "time"

type ResourceMetric struct {
	ID         int64     `json:"id"`
	ClusterID  int64     `json:"cluster_id"`
	NodeID     int64     `json:"node_id"`
	CPUUsage   float64   `json:"cpu_usage"`
	MemoryUsage float64  `json:"memory_usage"`
	DiskUsage  float64   `json:"disk_usage"`
	NetworkRX  float64   `json:"network_rx"`
	NetworkTX  float64   `json:"network_tx"`
	PodCount   int       `json:"pod_count"`
	RecordedAt time.Time `json:"recorded_at"`
}