package services

import (
	"container-orchestrator/models"
	"database/sql"
)

type MetricService struct {
	DB *sql.DB
}

func NewMetricService(db *sql.DB) *MetricService {
	return &MetricService{DB: db}
}

func (s *MetricService) GetAll() ([]models.ResourceMetric, error) {
	rows, err := s.DB.Query("SELECT id, cluster_id, node_id, cpu_usage, memory_usage, disk_usage, network_rx, network_tx, pod_count, recorded_at FROM resource_metrics ORDER BY recorded_at DESC LIMIT 100")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []models.ResourceMetric
	for rows.Next() {
		var m models.ResourceMetric
		if err := rows.Scan(&m.ID, &m.ClusterID, &m.NodeID, &m.CPUUsage, &m.MemoryUsage, &m.DiskUsage, &m.NetworkRX, &m.NetworkTX, &m.PodCount, &m.RecordedAt); err != nil {
			return nil, err
		}
		metrics = append(metrics, m)
	}
	return metrics, nil
}

func (s *MetricService) GetLatestByCluster(clusterID int64) (*models.ResourceMetric, error) {
	m := &models.ResourceMetric{}
	err := s.DB.QueryRow(
		"SELECT id, cluster_id, node_id, cpu_usage, memory_usage, disk_usage, network_rx, network_tx, pod_count, recorded_at FROM resource_metrics WHERE cluster_id = ? ORDER BY recorded_at DESC LIMIT 1", clusterID,
	).Scan(&m.ID, &m.ClusterID, &m.NodeID, &m.CPUUsage, &m.MemoryUsage, &m.DiskUsage, &m.NetworkRX, &m.NetworkTX, &m.PodCount, &m.RecordedAt)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (s *MetricService) GetAverageCPU() (float64, error) {
	var avg float64
	err := s.DB.QueryRow("SELECT COALESCE(AVG(cpu_usage), 0) FROM resource_metrics WHERE recorded_at > datetime('now', '-1 hour')").Scan(&avg)
	return avg, err
}

func (s *MetricService) GetAverageMemory() (float64, error) {
	var avg float64
	err := s.DB.QueryRow("SELECT COALESCE(AVG(memory_usage), 0) FROM resource_metrics WHERE recorded_at > datetime('now', '-1 hour')").Scan(&avg)
	return avg, err
}

func (s *MetricService) GetTotalPods() (int, error) {
	var total int
	err := s.DB.QueryRow("SELECT COALESCE(SUM(pod_count), 0) FROM resource_metrics WHERE recorded_at = (SELECT MAX(recorded_at) FROM resource_metrics)").Scan(&total)
	return total, err
}