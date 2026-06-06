package models

import "time"

type Node struct {
	ID        int64     `json:"id"`
	ClusterID int64     `json:"cluster_id"`
	Name      string    `json:"name"`
	IP        string    `json:"ip"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CPUCores  float64   `json:"cpu_cores"`
	MemoryGB  float64   `json:"memory_gb"`
	OS        string    `json:"os"`
	CreatedAt time.Time `json:"created_at"`
}