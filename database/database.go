package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB(dbPath string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	var err error
	DB, err = sql.Open("sqlite", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, err
	}

	DB.SetMaxOpenConns(1)

	if err := migrate(); err != nil {
		return nil, err
	}

	log.Println("数据库初始化完成")
	return DB, nil
}

func migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'admin',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS clusters (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		region TEXT NOT NULL,
		version TEXT NOT NULL DEFAULT 'v1.28',
		status TEXT NOT NULL DEFAULT 'active',
		node_count INTEGER NOT NULL DEFAULT 0,
		cpu_total REAL NOT NULL DEFAULT 0,
		memory_total REAL NOT NULL DEFAULT 0,
		description TEXT NOT NULL DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS nodes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		cluster_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		ip TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'worker',
		status TEXT NOT NULL DEFAULT 'ready',
		cpu_cores REAL NOT NULL DEFAULT 0,
		memory_gb REAL NOT NULL DEFAULT 0,
		os TEXT NOT NULL DEFAULT 'Linux',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (cluster_id) REFERENCES clusters(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS services (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		cluster_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		image TEXT NOT NULL,
		port INTEGER NOT NULL DEFAULT 80,
		replicas INTEGER NOT NULL DEFAULT 1,
		status TEXT NOT NULL DEFAULT 'running',
		service_type TEXT NOT NULL DEFAULT 'ClusterIP',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (cluster_id) REFERENCES clusters(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS deployments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		service_id INTEGER NOT NULL,
		cluster_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		version TEXT NOT NULL DEFAULT 'v1.0.0',
		replicas INTEGER NOT NULL DEFAULT 1,
		ready_replicas INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'pending',
		strategy TEXT NOT NULL DEFAULT 'RollingUpdate',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (service_id) REFERENCES services(id) ON DELETE CASCADE,
		FOREIGN KEY (cluster_id) REFERENCES clusters(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS scaling_policies (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		service_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		policy_type TEXT NOT NULL DEFAULT 'cpu',
		min_replicas INTEGER NOT NULL DEFAULT 1,
		max_replicas INTEGER NOT NULL DEFAULT 10,
		threshold REAL NOT NULL DEFAULT 80,
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (service_id) REFERENCES services(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS resource_metrics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		cluster_id INTEGER NOT NULL,
		node_id INTEGER DEFAULT 0,
		cpu_usage REAL NOT NULL DEFAULT 0,
		memory_usage REAL NOT NULL DEFAULT 0,
		disk_usage REAL NOT NULL DEFAULT 0,
		network_rx REAL NOT NULL DEFAULT 0,
		network_tx REAL NOT NULL DEFAULT 0,
		pod_count INTEGER NOT NULL DEFAULT 0,
		recorded_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (cluster_id) REFERENCES clusters(id) ON DELETE CASCADE
	);
	`

	_, err := DB.Exec(schema)
	return err
}