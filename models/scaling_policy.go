package models

import "time"

type ScalingPolicy struct {
	ID          int64     `json:"id"`
	ServiceID   int64     `json:"service_id"`
	Name        string    `json:"name"`
	PolicyType  string    `json:"policy_type"`
	MinReplicas int       `json:"min_replicas"`
	MaxReplicas int       `json:"max_replicas"`
	Threshold   float64   `json:"threshold"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
}