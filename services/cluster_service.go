package services

import (
	"container-orchestrator/models"
	"database/sql"
)

type ClusterService struct {
	DB *sql.DB
}

func NewClusterService(db *sql.DB) *ClusterService {
	return &ClusterService{DB: db}
}

func (s *ClusterService) GetAll() ([]models.Cluster, error) {
	rows, err := s.DB.Query("SELECT id, name, region, version, status, node_count, cpu_total, memory_total, description, created_at FROM clusters ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clusters []models.Cluster
	for rows.Next() {
		var c models.Cluster
		if err := rows.Scan(&c.ID, &c.Name, &c.Region, &c.Version, &c.Status, &c.NodeCount, &c.CPUTotal, &c.MemoryTotal, &c.Description, &c.CreatedAt); err != nil {
			return nil, err
		}
		clusters = append(clusters, c)
	}
	return clusters, nil
}

func (s *ClusterService) GetByID(id int64) (*models.Cluster, error) {
	c := &models.Cluster{}
	err := s.DB.QueryRow(
		"SELECT id, name, region, version, status, node_count, cpu_total, memory_total, description, created_at FROM clusters WHERE id = ?", id,
	).Scan(&c.ID, &c.Name, &c.Region, &c.Version, &c.Status, &c.NodeCount, &c.CPUTotal, &c.MemoryTotal, &c.Description, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (s *ClusterService) Create(cluster *models.Cluster) (int64, error) {
	result, err := s.DB.Exec(
		"INSERT INTO clusters (name, region, version, status, node_count, cpu_total, memory_total, description) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		cluster.Name, cluster.Region, cluster.Version, cluster.Status, cluster.NodeCount, cluster.CPUTotal, cluster.MemoryTotal, cluster.Description,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *ClusterService) GetCount() (int, error) {
	var count int
	err := s.DB.QueryRow("SELECT COUNT(*) FROM clusters").Scan(&count)
	return count, err
}

func (s *ClusterService) GetTotalCPU() (float64, error) {
	var total float64
	err := s.DB.QueryRow("SELECT COALESCE(SUM(cpu_total), 0) FROM clusters").Scan(&total)
	return total, err
}

func (s *ClusterService) GetTotalMemory() (float64, error) {
	var total float64
	err := s.DB.QueryRow("SELECT COALESCE(SUM(memory_total), 0) FROM clusters").Scan(&total)
	return total, err
}