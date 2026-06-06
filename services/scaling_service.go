package services

import (
	"container-orchestrator/models"
	"database/sql"
)

type ScalingService struct {
	DB *sql.DB
}

func NewScalingService(db *sql.DB) *ScalingService {
	return &ScalingService{DB: db}
}

func (s *ScalingService) GetAll() ([]models.ScalingPolicy, error) {
	rows, err := s.DB.Query("SELECT id, service_id, name, policy_type, min_replicas, max_replicas, threshold, enabled, created_at FROM scaling_policies ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policies []models.ScalingPolicy
	for rows.Next() {
		var p models.ScalingPolicy
		var enabled int
		if err := rows.Scan(&p.ID, &p.ServiceID, &p.Name, &p.PolicyType, &p.MinReplicas, &p.MaxReplicas, &p.Threshold, &enabled, &p.CreatedAt); err != nil {
			return nil, err
		}
		p.Enabled = enabled == 1
		policies = append(policies, p)
	}
	return policies, nil
}

func (s *ScalingService) Create(p *models.ScalingPolicy) (int64, error) {
	enabled := 0
	if p.Enabled {
		enabled = 1
	}
	result, err := s.DB.Exec(
		"INSERT INTO scaling_policies (service_id, name, policy_type, min_replicas, max_replicas, threshold, enabled) VALUES (?, ?, ?, ?, ?, ?, ?)",
		p.ServiceID, p.Name, p.PolicyType, p.MinReplicas, p.MaxReplicas, p.Threshold, enabled,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *ScalingService) GetCount() (int, error) {
	var count int
	err := s.DB.QueryRow("SELECT COUNT(*) FROM scaling_policies WHERE enabled = 1").Scan(&count)
	return count, err
}