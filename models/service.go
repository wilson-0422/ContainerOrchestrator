package models

import "time"

type Service struct {
	ID          int64     `json:"id"`
	ClusterID   int64     `json:"cluster_id"`
	Name        string    `json:"name"`
	Image       string    `json:"image"`
	Port        int       `json:"port"`
	Replicas    int       `json:"replicas"`
	Status      string    `json:"status"`
	ServiceType string    `json:"service_type"`
	CreatedAt   time.Time `json:"created_at"`
}