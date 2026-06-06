package services

import (
	"container-orchestrator/models"
	"database/sql"
)

type ServiceService struct {
	DB *sql.DB
}

func NewServiceService(db *sql.DB) *ServiceService {
	return &ServiceService{DB: db}
}

func (s *ServiceService) GetAll() ([]models.Service, error) {
	rows, err := s.DB.Query("SELECT id, cluster_id, name, image, port, replicas, status, service_type, created_at FROM services ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []models.Service
	for rows.Next() {
		var svc models.Service
		if err := rows.Scan(&svc.ID, &svc.ClusterID, &svc.Name, &svc.Image, &svc.Port, &svc.Replicas, &svc.Status, &svc.ServiceType, &svc.CreatedAt); err != nil {
			return nil, err
		}
		services = append(services, svc)
	}
	return services, nil
}

func (s *ServiceService) GetByID(id int64) (*models.Service, error) {
	svc := &models.Service{}
	err := s.DB.QueryRow(
		"SELECT id, cluster_id, name, image, port, replicas, status, service_type, created_at FROM services WHERE id = ?", id,
	).Scan(&svc.ID, &svc.ClusterID, &svc.Name, &svc.Image, &svc.Port, &svc.Replicas, &svc.Status, &svc.ServiceType, &svc.CreatedAt)
	if err != nil {
		return nil, err
	}
	return svc, nil
}

func (s *ServiceService) Create(svc *models.Service) (int64, error) {
	result, err := s.DB.Exec(
		"INSERT INTO services (cluster_id, name, image, port, replicas, status, service_type) VALUES (?, ?, ?, ?, ?, ?, ?)",
		svc.ClusterID, svc.Name, svc.Image, svc.Port, svc.Replicas, svc.Status, svc.ServiceType,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *ServiceService) GetCount() (int, error) {
	var count int
	err := s.DB.QueryRow("SELECT COUNT(*) FROM services").Scan(&count)
	return count, err
}

func (s *ServiceService) GetByClusterID(clusterID int64) ([]models.Service, error) {
	rows, err := s.DB.Query("SELECT id, cluster_id, name, image, port, replicas, status, service_type, created_at FROM services WHERE cluster_id = ? ORDER BY id DESC", clusterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []models.Service
	for rows.Next() {
		var svc models.Service
		if err := rows.Scan(&svc.ID, &svc.ClusterID, &svc.Name, &svc.Image, &svc.Port, &svc.Replicas, &svc.Status, &svc.ServiceType, &svc.CreatedAt); err != nil {
			return nil, err
		}
		services = append(services, svc)
	}
	return services, nil
}