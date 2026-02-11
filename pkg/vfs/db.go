package vfs

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// DB 数据库连接
type DB struct {
	conn *sql.DB
}

// NewDB 创建新的数据库连接
func NewDB(dbPath string) (*DB, error) {
	Info("Opening database: %s", dbPath)
	start := time.Now()
	
	// 确保目录存在
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}
	Debug("Created directory: %s", dir)

	conn, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_synchronous=NORMAL&_cache_size=-64000")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 设置连接池
	conn.SetMaxOpenConns(10)
	conn.SetMaxIdleConns(5)
	Debug("Database connection pool configured")

	db := &DB{conn: conn}
	if err := db.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to init schema: %w", err)
	}

	Info("Database opened in %v", time.Since(start))
	return db, nil
}

// Close 关闭数据库连接
func (db *DB) Close() error {
	return db.conn.Close()
}

// initSchema 初始化数据库表结构
func (db *DB) initSchema() error {
	schema := `
	-- 用户表
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		api_key TEXT UNIQUE NOT NULL,
		is_root INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- 用户组表
	CREATE TABLE IF NOT EXISTS groups (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT UNIQUE NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	-- 用户-组关联表
	CREATE TABLE IF NOT EXISTS user_groups (
		user_id INTEGER NOT NULL,
		group_id INTEGER NOT NULL,
		PRIMARY KEY (user_id, group_id),
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE
	);

	-- 文件/目录表
	CREATE TABLE IF NOT EXISTS files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		parent_id INTEGER,
		is_dir INTEGER DEFAULT 0,
		content TEXT DEFAULT '',
		owner_id INTEGER NOT NULL,
		group_id INTEGER NOT NULL,
		permissions INTEGER DEFAULT 644,
		level INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (parent_id) REFERENCES files(id) ON DELETE CASCADE,
		FOREIGN KEY (owner_id) REFERENCES users(id),
		FOREIGN KEY (group_id) REFERENCES groups(id),
		UNIQUE(parent_id, name)
	);

	-- 创建索引
	CREATE INDEX IF NOT EXISTS idx_files_parent ON files(parent_id);
	CREATE INDEX IF NOT EXISTS idx_files_name ON files(name);
	CREATE INDEX IF NOT EXISTS idx_files_owner ON files(owner_id);
	CREATE INDEX IF NOT EXISTS idx_files_group ON files(group_id);
	CREATE INDEX IF NOT EXISTS idx_files_level ON files(level);
	CREATE INDEX IF NOT EXISTS idx_files_content ON files(content);
	CREATE INDEX IF NOT EXISTS idx_users_api_key ON users(api_key);
	`

	_, err := db.conn.Exec(schema)
	return err
}

// GetDB 获取原始数据库连接
func (db *DB) GetDB() *sql.DB {
	return db.conn
}
