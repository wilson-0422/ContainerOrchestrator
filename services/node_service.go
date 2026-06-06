package services

import (
	"container-orchestrator/models"
	"database/sql"
)

type NodeService struct {
	DB *sql.DB
}

func NewNodeService(db *sql.DB) *NodeService {
	return &NodeService{DB: db}
}

func (s *NodeService) GetAll() ([]models.Node, error) {
	rows, err := s.DB.Query("SELECT id, cluster_id, name, ip, role, status, cpu_cores, memory_gb, os, created_at FROM nodes ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []models.Node
	for rows.Next() {
		var n models.Node
		if err := rows.Scan(&n.ID, &n.ClusterID, &n.Name, &n.IP, &n.Role, &n.Status, &n.CPUCores, &n.MemoryGB, &n.OS, &n.CreatedAt); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

func (s *NodeService) GetByID(id int64) (*models.Node, error) {
	n := &models.Node{}
	err := s.DB.QueryRow(
		"SELECT id, cluster_id, name, ip, role, status, cpu_cores, memory_gb, os, created_at FROM nodes WHERE id = ?", id,
	).Scan(&n.ID, &n.ClusterID, &n.Name, &n.IP, &n.Role, &n.Status, &n.CPUCores, &n.MemoryGB, &n.OS, &n.CreatedAt)
	if err != nil {
		return nil, err
	}
	return n, nil
}

func (s *NodeService) GetByClusterID(clusterID int64) ([]models.Node, error) {
	rows, err := s.DB.Query("SELECT id, cluster_id, name, ip, role, status, cpu_cores, memory_gb, os, created_at FROM nodes WHERE cluster_id = ? ORDER BY id DESC", clusterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var nodes []models.Node
	for rows.Next() {
		var n models.Node
		if err := rows.Scan(&n.ID, &n.ClusterID, &n.Name, &n.IP, &n.Role, &n.Status, &n.CPUCores, &n.MemoryGB, &n.OS, &n.CreatedAt); err != nil {
			return nil, err
		}
		nodes = append(nodes, n)
	}
	return nodes, nil
}

func (s *NodeService) GetCount() (int, error) {
	var count int
	err := s.DB.QueryRow("SELECT COUNT(*) FROM nodes").Scan(&count)
	return count, err
}