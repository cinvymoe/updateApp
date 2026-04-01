package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// DB 数据库管理器
type DB struct {
	conn *sql.DB
}

// NewDB 创建数据库连接
func NewDB(dataDir string) (*DB, error) {
	// 确保目录存在
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	dbPath := filepath.Join(dataDir, "server.db")
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 设置连接池参数
	conn.SetMaxOpenConns(25)
	conn.SetMaxIdleConns(5)
	conn.SetConnMaxLifetime(5 * time.Minute)

	db := &DB{conn: conn}

	// 初始化表结构
	if err := db.initTables(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to initialize tables: %w", err)
	}

	return db, nil
}

// Close 关闭数据库连接
func (db *DB) Close() error {
	return db.conn.Close()
}

// initTables 初始化数据库表
func (db *DB) initTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS products (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT,
		version TEXT NOT NULL,
		enabled INTEGER NOT NULL DEFAULT 1,
		auto_upgrade INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS product_versions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		product_id TEXT NOT NULL,
		version TEXT NOT NULL,
		file_path TEXT NOT NULL,
		file_size INTEGER NOT NULL DEFAULT 0,
		checksum TEXT,
		release_notes TEXT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(product_id, version),
		FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS device_groups (
		group_id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		description TEXT,
		product_id TEXT NOT NULL,
		target_version TEXT,
		auto_upgrade INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS device_group_members (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		group_id TEXT NOT NULL,
		device_id TEXT NOT NULL,
		added_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(group_id, device_id),
		FOREIGN KEY (group_id) REFERENCES device_groups(group_id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS devices (
		device_id TEXT PRIMARY KEY,
		product_id TEXT NOT NULL,
		group_id TEXT,
		device_name TEXT,
		current_version TEXT NOT NULL,
		current_partition TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'online',
		ip_address TEXT,
		last_heartbeat DATETIME NOT NULL,
		boot_time DATETIME,
		uptime INTEGER DEFAULT 0,
		registered_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		hardware_info TEXT,
		os_info TEXT,
		network_info TEXT,
		upgrade_history TEXT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE RESTRICT
	);

	CREATE TABLE IF NOT EXISTS command_history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		command_id TEXT NOT NULL UNIQUE,
		device_id TEXT NOT NULL,
		type TEXT NOT NULL,
		params TEXT,
		priority INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL,
		created_at DATETIME NOT NULL,
		sent_at DATETIME,
		executed_at DATETIME,
		expires_at DATETIME NOT NULL,
		result TEXT,
		error_message TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_product_versions_product_id ON product_versions(product_id);
	CREATE INDEX IF NOT EXISTS idx_device_groups_product_id ON device_groups(product_id);
	CREATE INDEX IF NOT EXISTS idx_device_group_members_group_id ON device_group_members(group_id);
	CREATE INDEX IF NOT EXISTS idx_device_group_members_device_id ON device_group_members(device_id);
	CREATE INDEX IF NOT EXISTS idx_devices_product_id ON devices(product_id);
	CREATE INDEX IF NOT EXISTS idx_devices_group_id ON devices(group_id);
	CREATE INDEX IF NOT EXISTS idx_devices_status ON devices(status);
	CREATE INDEX IF NOT EXISTS idx_devices_last_heartbeat ON devices(last_heartbeat);
	CREATE INDEX IF NOT EXISTS idx_command_history_device_id ON command_history(device_id);
	CREATE INDEX IF NOT EXISTS idx_command_history_status ON command_history(status);
	CREATE INDEX IF NOT EXISTS idx_command_history_created_at ON command_history(created_at);
	`

	_, err := db.conn.Exec(schema)
	return err
}
