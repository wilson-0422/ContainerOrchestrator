package seed

import (
	"container-orchestrator/database"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"math/rand"
	"time"
)

func hashPassword(s string) string {
	h := sha256.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

func Run() {
	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count > 0 {
		return
	}

	log.Println("初始化种子数据...")

	database.DB.Exec("INSERT INTO users (username, password, role) VALUES (?, ?, ?)", "admin", hashPassword("admin123"), "admin")

	database.DB.Exec(`INSERT INTO clusters (name, region, version, status, node_count, cpu_total, memory_total, description) VALUES 
		('生产集群-北京', '华北-北京', 'v1.28.5', 'active', 12, 64, 256, '生产环境主集群，承载核心业务'),
		('生产集群-上海', '华东-上海', 'v1.28.5', 'active', 8, 48, 192, '华东区域生产集群'),
		('测试集群', '华北-北京', 'v1.29.0', 'active', 5, 24, 96, '测试环境集群，用于功能验证'),
		('开发集群', '华东-上海', 'v1.29.0', 'active', 3, 16, 64, '开发环境集群')`)

	nodeNames := []string{"node-01", "node-02", "node-03", "node-04", "node-05", "node-06", "node-07", "node-08", "node-09", "node-10", "node-11", "node-12"}
	nodeRoles := []string{"master", "master", "master", "worker", "worker", "worker", "worker", "worker", "worker", "worker", "worker", "worker"}
	nodeStatuses := []string{"ready", "ready", "ready", "ready", "ready", "ready", "ready", "ready", "ready", "ready", "notready", "ready"}
	nodeCPUs := []float64{16, 16, 16, 8, 8, 8, 8, 4, 4, 4, 4, 4}
	nodeMems := []float64{64, 64, 64, 32, 32, 32, 32, 16, 16, 16, 16, 16}

	for i := 0; i < 12; i++ {
		clusterID := int64(1)
		if i >= 8 {
			clusterID = 2
		}
		database.DB.Exec("INSERT INTO nodes (cluster_id, name, ip, role, status, cpu_cores, memory_gb, os) VALUES (?, ?, ?, ?, ?, ?, ?, 'Ubuntu 22.04')",
			clusterID, nodeNames[i], "10.0.1."+string(rune('0'+i+1)), nodeRoles[i], nodeStatuses[i], nodeCPUs[i], nodeMems[i])
	}

	database.DB.Exec(`INSERT INTO services (cluster_id, name, image, port, replicas, status, service_type) VALUES 
		(1, 'api-gateway', 'nginx:1.25', 80, 3, 'running', 'LoadBalancer'),
		(1, 'user-service', 'user-service:v2.1.0', 8080, 5, 'running', 'ClusterIP'),
		(1, 'order-service', 'order-service:v1.8.3', 8081, 4, 'running', 'ClusterIP'),
		(1, 'payment-service', 'payment-service:v3.0.1', 8082, 3, 'running', 'ClusterIP'),
		(2, 'notification-service', 'notification-service:v1.2.0', 8083, 2, 'running', 'ClusterIP'),
		(2, 'log-service', 'fluentd:v1.16', 24224, 2, 'running', 'DaemonSet'),
		(3, 'redis-cache', 'redis:7.2', 6379, 1, 'running', 'ClusterIP'),
		(3, 'mysql-db', 'mysql:8.0', 3306, 1, 'running', 'ClusterIP')`)

	database.DB.Exec(`INSERT INTO deployments (service_id, cluster_id, name, version, replicas, ready_replicas, status, strategy) VALUES 
		(1, 1, 'api-gateway-deploy', 'v2.0.0', 3, 3, 'running', 'RollingUpdate'),
		(2, 1, 'user-service-deploy', 'v2.1.0', 5, 5, 'running', 'RollingUpdate'),
		(3, 1, 'order-service-deploy', 'v1.8.3', 4, 4, 'running', 'RollingUpdate'),
		(4, 1, 'payment-service-deploy', 'v3.0.1', 3, 3, 'running', 'RollingUpdate'),
		(5, 2, 'notification-deploy', 'v1.2.0', 2, 2, 'running', 'RollingUpdate'),
		(6, 2, 'log-service-deploy', 'v1.16.0', 2, 2, 'running', 'RollingUpdate'),
		(7, 3, 'redis-deploy', 'v7.2.0', 1, 1, 'running', 'Recreate'),
		(8, 3, 'mysql-deploy', 'v8.0.0', 1, 1, 'running', 'Recreate')`)

	database.DB.Exec(`INSERT INTO scaling_policies (service_id, name, policy_type, min_replicas, max_replicas, threshold, enabled) VALUES 
		(1, 'API网关-CPU弹性', 'cpu', 2, 10, 70, 1),
		(2, '用户服务-CPU弹性', 'cpu', 3, 15, 75, 1),
		(3, '订单服务-内存弹性', 'memory', 2, 12, 80, 1),
		(4, '支付服务-CPU弹性', 'cpu', 2, 8, 65, 1),
		(5, '通知服务-请求量弹性', 'requests', 1, 6, 1000, 1)`)

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	now := time.Now()
	for i := 0; i < 48; i++ {
		t := now.Add(-time.Duration(48-i) * 30 * time.Minute)
		for _, clusterID := range []int64{1, 2, 3, 4} {
			cpuUsage := 25.0 + r.Float64()*50.0
			memUsage := 30.0 + r.Float64()*45.0
			diskUsage := 40.0 + r.Float64()*30.0
			rx := r.Float64() * 1024
			tx := r.Float64() * 512
			podCount := 20 + r.Intn(30)
			database.DB.Exec("INSERT INTO resource_metrics (cluster_id, node_id, cpu_usage, memory_usage, disk_usage, network_rx, network_tx, pod_count, recorded_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
				clusterID, 0, cpuUsage, memUsage, diskUsage, rx, tx, podCount, t.Format("2006-01-02 15:04:05"))
		}
	}

	log.Println("种子数据初始化完成")
}