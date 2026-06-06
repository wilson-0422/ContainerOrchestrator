package models

import "time"

type Deployment struct {
	ID            int64     `json:"id"`
	ServiceID     int64     `json:"service_id"`
	ClusterID     int64     `json:"cluster_id"`
	Name          string    `json:"name"`
	Version       string    `json:"version"`
	Replicas      int       `json:"replicas"`
	ReadyReplicas int       `json:"ready_replicas"`
	Status        string    `json:"status"`
	Strategy      string    `json:"strategy"`
	CreatedAt     time.Time `json:"created_at"`
}