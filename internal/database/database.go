package database

import (
	"database/sql"
	"fmt"
	"log"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// DB 数据库连接
type DB struct {
	conn *sql.DB
}

// NewDB 创建数据库连接
func NewDB(dataDir string) (*DB, error) {
	// 确保数据目录存在
	dbPath := filepath.Join(dataDir, "sms.db")
	
	// 打开数据库连接
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %v", err)
	}

	// 设置连接池
	conn.SetMaxOpenConns(10)
	conn.SetMaxIdleConns(5)
	conn.SetConnMaxLifetime(time.Hour)

	db := &DB{conn: conn}

	// 初始化表结构
	if err := db.initTables(); err != nil {
		conn.Close()
		return nil, err
	}

	log.Printf("数据库初始化成功: %s", dbPath)
	return db, nil
}

// initTables 初始化数据库表
func (db *DB) initTables() error {
	// 创建消息表
	createMessagesTable := `
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sender TEXT NOT NULL,
		content TEXT NOT NULL,
		sms_type TEXT NOT NULL,
		verification_code TEXT,
		source TEXT,
		received_at DATETIME NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE INDEX IF NOT EXISTS idx_messages_received_at ON messages(received_at);
	CREATE INDEX IF NOT EXISTS idx_messages_sender ON messages(sender);
	CREATE INDEX IF NOT EXISTS idx_messages_type ON messages(sms_type);
	CREATE INDEX IF NOT EXISTS idx_messages_verification ON messages(verification_code) WHERE verification_code IS NOT NULL;
	`

	if _, err := db.conn.Exec(createMessagesTable); err != nil {
		return fmt.Errorf("创建消息表失败: %v", err)
	}

	log.Println("数据库表初始化完成")
	return nil
}

// Close 关闭数据库连接
func (db *DB) Close() error {
	if db.conn != nil {
		return db.conn.Close()
	}
	return nil
}

// GetConnection 获取原始数据库连接
func (db *DB) GetConnection() *sql.DB {
	return db.conn
}

