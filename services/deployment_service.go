package services

import (
	"container-orchestrator/models"
	"database/sql"
)

type DeploymentService struct {
	DB *sql.DB
}

func NewDeploymentService(db *sql.DB) *DeploymentService {
	return &DeploymentService{DB: db}
}

func (s *DeploymentService) GetAll() ([]models.Deployment, error) {
	rows, err := s.DB.Query("SELECT id, service_id, cluster_id, name, version, replicas, ready_replicas, status, strategy, created_at FROM deployments ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deployments []models.Deployment
	for rows.Next() {
		var d models.Deployment
		if err := rows.Scan(&d.ID, &d.ServiceID, &d.ClusterID, &d.Name, &d.Version, &d.Replicas, &d.ReadyReplicas, &d.Status, &d.Strategy, &d.CreatedAt); err != nil {
			return nil, err
		}
		deployments = append(deployments, d)
	}
	return deployments, nil
}

func (s *DeploymentService) GetByID(id int64) (*models.Deployment, error) {
	d := &models.Deployment{}
	err := s.DB.QueryRow(
		"SELECT id, service_id, cluster_id, name, version, replicas, ready_replicas, status, strategy, created_at FROM deployments WHERE id = ?", id,
	).Scan(&d.ID, &d.ServiceID, &d.ClusterID, &d.Name, &d.Version, &d.Replicas, &d.ReadyReplicas, &d.Status, &d.Strategy, &d.CreatedAt)
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (s *DeploymentService) Create(d *models.Deployment) (int64, error) {
	result, err := s.DB.Exec(
		"INSERT INTO deployments (service_id, cluster_id, name, version, replicas, ready_replicas, status, strategy) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		d.ServiceID, d.ClusterID, d.Name, d.Version, d.Replicas, d.ReadyReplicas, d.Status, d.Strategy,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *DeploymentService) GetCount() (int, error) {
	var count int
	err := s.DB.QueryRow("SELECT COUNT(*) FROM deployments").Scan(&count)
	return count, err
}