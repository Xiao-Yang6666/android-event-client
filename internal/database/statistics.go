package database

import (
	"time"
)

// Statistics 统计数据
type Statistics struct {
	TotalMessages      int                       `json:"total_messages"`
	MessagesByType     map[string]int            `json:"messages_by_type"`
	MessagesBySender   map[string]int            `json:"messages_by_sender"`
	VerificationCodes  int                       `json:"verification_codes"`
	TopSenders         []SenderCount             `json:"top_senders"`
	HourlyDistribution map[string]int            `json:"hourly_distribution"`
	DailyStats         map[string]DailyStatistic `json:"daily_stats"`
	LastUpdated        time.Time                 `json:"last_updated"`
}

// SenderCount 发送方计数
type SenderCount struct {
	Sender string `json:"sender"`
	Count  int    `json:"count"`
}

// DailyStatistic 每日统计
type DailyStatistic struct {
	Date              string         `json:"date"`
	TotalMessages     int            `json:"total_messages"`
	VerificationCodes int            `json:"verification_codes"`
	MessagesByType    map[string]int `json:"messages_by_type"`
}

// GetStatistics 获取统计数据
func (db *DB) GetStatistics() (*Statistics, error) {
	stats := &Statistics{
		MessagesByType:     make(map[string]int),
		MessagesBySender:   make(map[string]int),
		TopSenders:         make([]SenderCount, 0),
		HourlyDistribution: make(map[string]int),
		DailyStats:         make(map[string]DailyStatistic),
	}

	// 总消息数
	if err := db.conn.QueryRow("SELECT COUNT(*) FROM messages").Scan(&stats.TotalMessages); err != nil {
		return nil, err
	}

	// 设置最后更新时间为当前时间
	stats.LastUpdated = time.Now()

	// 验证码数量
	if err := db.conn.QueryRow("SELECT COUNT(*) FROM messages WHERE verification_code IS NOT NULL AND verification_code != ''").Scan(&stats.VerificationCodes); err != nil {
		return nil, err
	}

	// 按类型统计
	rows, err := db.conn.Query("SELECT sms_type, COUNT(*) as count FROM messages GROUP BY sms_type")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var smsType string
		var count int
		if err := rows.Scan(&smsType, &count); err != nil {
			rows.Close()
			return nil, err
		}
		stats.MessagesByType[smsType] = count
	}
	rows.Close()

	// 按发送方统计
	rows, err = db.conn.Query("SELECT sender, COUNT(*) as count FROM messages GROUP BY sender")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var sender string
		var count int
		if err := rows.Scan(&sender, &count); err != nil {
			rows.Close()
			return nil, err
		}
		stats.MessagesBySender[sender] = count
	}
	rows.Close()

	// TOP 10 发送方
	rows, err = db.conn.Query("SELECT sender, COUNT(*) as count FROM messages GROUP BY sender ORDER BY count DESC LIMIT 10")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var sc SenderCount
		if err := rows.Scan(&sc.Sender, &sc.Count); err != nil {
			rows.Close()
			return nil, err
		}
		stats.TopSenders = append(stats.TopSenders, sc)
	}
	rows.Close()

	// 小时分布
	rows, err = db.conn.Query("SELECT strftime('%H', received_at) as hour, COUNT(*) as count FROM messages WHERE received_at IS NOT NULL GROUP BY hour")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var hour string
		var count int
		if err := rows.Scan(&hour, &count); err != nil {
			rows.Close()
			return nil, err
		}
		stats.HourlyDistribution[hour] = count
	}
	rows.Close()

	// 每日统计（最近30天）
	rows, err = db.conn.Query(`
		SELECT 
			DATE(received_at) as date,
			COUNT(*) as total,
			SUM(CASE WHEN verification_code IS NOT NULL AND verification_code != '' THEN 1 ELSE 0 END) as codes,
			sms_type,
			COUNT(*) as type_count
		FROM messages
		WHERE received_at IS NOT NULL AND DATE(received_at) >= DATE('now', '-30 days')
		GROUP BY date, sms_type
		ORDER BY date DESC
	`)
	if err != nil {
		return nil, err
	}

	dailyMap := make(map[string]*DailyStatistic)
	for rows.Next() {
		var date, smsType string
		var total, codes, typeCount int
		if err := rows.Scan(&date, &total, &codes, &smsType, &typeCount); err != nil {
			rows.Close()
			return nil, err
		}

		if _, exists := dailyMap[date]; !exists {
			dailyMap[date] = &DailyStatistic{
				Date:              date,
				TotalMessages:     total,
				VerificationCodes: codes,
				MessagesByType:    make(map[string]int),
			}
		}
		dailyMap[date].MessagesByType[smsType] = typeCount
	}
	rows.Close()

	for date, stat := range dailyMap {
		stats.DailyStats[date] = *stat
	}

	return stats, nil
}

// GetLogDates 获取有日志的日期列表
func (db *DB) GetLogDates() ([]string, error) {
	query := `
		SELECT DISTINCT DATE(received_at) as date
		FROM messages
		WHERE received_at IS NOT NULL
		ORDER BY date DESC
		LIMIT 100
	`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dates []string
	for rows.Next() {
		var date string
		if err := rows.Scan(&date); err != nil {
			return nil, err
		}
		dates = append(dates, date)
	}

	return dates, rows.Err()
}
