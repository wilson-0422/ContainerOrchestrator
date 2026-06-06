package models

import "time"

type Cluster struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Region      string    `json:"region"`
	Version     string    `json:"version"`
	Status      string    `json:"status"`
	NodeCount   int       `json:"node_count"`
	CPUTotal    float64   `json:"cpu_total"`
	MemoryTotal float64   `json:"memory_total"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}