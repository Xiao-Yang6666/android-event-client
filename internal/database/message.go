package database

import (
	"database/sql"
	"fmt"
	"time"
)

// Message 消息记录
type Message struct {
	ID               int64
	Sender           string
	Content          string
	SMSType          string
	VerificationCode string
	Source           string
	ReceivedAt       time.Time
	CreatedAt        time.Time
}

// SaveMessage 保存消息到数据库
func (db *DB) SaveMessage(msg *Message) error {
	query := `
		INSERT INTO messages (sender, content, sms_type, verification_code, source, received_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	// 将时间格式化为SQLite兼容的格式 (YYYY-MM-DD HH:MM:SS)
	receivedAtStr := msg.ReceivedAt.Format("2006-01-02 15:04:05")

	result, err := db.conn.Exec(query,
		msg.Sender,
		msg.Content,
		msg.SMSType,
		sql.NullString{String: msg.VerificationCode, Valid: msg.VerificationCode != ""},
		msg.Source,
		receivedAtStr,
	)

	if err != nil {
		return fmt.Errorf("保存消息失败: %v", err)
	}

	id, err := result.LastInsertId()
	if err == nil {
		msg.ID = id
	}

	return nil
}

// GetMessages 获取消息列表
func (db *DB) GetMessages(limit, offset int) ([]*Message, error) {
	query := `
		SELECT id, sender, content, sms_type, COALESCE(verification_code, ''), source, received_at, created_at
		FROM messages
		ORDER BY received_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := db.conn.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*Message
	for rows.Next() {
		msg := &Message{}
		err := rows.Scan(
			&msg.ID,
			&msg.Sender,
			&msg.Content,
			&msg.SMSType,
			&msg.VerificationCode,
			&msg.Source,
			&msg.ReceivedAt,
			&msg.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, rows.Err()
}

// GetMessagesByDate 获取指定日期的消息
func (db *DB) GetMessagesByDate(date string) ([]*Message, error) {
	query := `
		SELECT id, sender, content, sms_type, COALESCE(verification_code, ''), source, received_at, created_at
		FROM messages
		WHERE DATE(received_at) = ?
		ORDER BY received_at DESC
	`

	rows, err := db.conn.Query(query, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*Message
	for rows.Next() {
		msg := &Message{}
		err := rows.Scan(
			&msg.ID,
			&msg.Sender,
			&msg.Content,
			&msg.SMSType,
			&msg.VerificationCode,
			&msg.Source,
			&msg.ReceivedAt,
			&msg.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, rows.Err()
}

// GetTotalCount 获取消息总数
func (db *DB) GetTotalCount() (int, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM messages").Scan(&count)
	return count, err
}

// GetVerificationCodeCount 获取验证码消息数量
func (db *DB) GetVerificationCodeCount() (int, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM messages WHERE verification_code IS NOT NULL AND verification_code != ''").Scan(&count)
	return count, err
}

// GetMessagesWithFilter 根据条件获取消息列表
func (db *DB) GetMessagesWithFilter(limit, offset int, smsType, sender, keyword, startDate, endDate string) ([]*Message, error) {
	query := `
		SELECT id, sender, content, sms_type, COALESCE(verification_code, ''), source, received_at, created_at
		FROM messages
		WHERE 1=1
	`
	args := []interface{}{}

	if smsType != "" {
		query += " AND sms_type = ?"
		args = append(args, smsType)
	}

	if sender != "" {
		query += " AND sender LIKE ?"
		args = append(args, "%"+sender+"%")
	}

	if keyword != "" {
		query += " AND content LIKE ?"
		args = append(args, "%"+keyword+"%")
	}

	if startDate != "" {
		query += " AND DATE(received_at) >= ?"
		args = append(args, startDate)
	}

	if endDate != "" {
		query += " AND DATE(received_at) <= ?"
		args = append(args, endDate)
	}

	query += " ORDER BY received_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []*Message
	for rows.Next() {
		msg := &Message{}
		err := rows.Scan(
			&msg.ID,
			&msg.Sender,
			&msg.Content,
			&msg.SMSType,
			&msg.VerificationCode,
			&msg.Source,
			&msg.ReceivedAt,
			&msg.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, rows.Err()
}

// GetMessagesCountWithFilter 根据条件获取消息总数
func (db *DB) GetMessagesCountWithFilter(smsType, sender, keyword, startDate, endDate string) (int, error) {
	query := "SELECT COUNT(*) FROM messages WHERE 1=1"
	args := []interface{}{}

	if smsType != "" {
		query += " AND sms_type = ?"
		args = append(args, smsType)
	}

	if sender != "" {
		query += " AND sender LIKE ?"
		args = append(args, "%"+sender+"%")
	}

	if keyword != "" {
		query += " AND content LIKE ?"
		args = append(args, "%"+keyword+"%")
	}

	if startDate != "" {
		query += " AND DATE(received_at) >= ?"
		args = append(args, startDate)
	}

	if endDate != "" {
		query += " AND DATE(received_at) <= ?"
		args = append(args, endDate)
	}

	var count int
	err := db.conn.QueryRow(query, args...).Scan(&count)
	return count, err
}
