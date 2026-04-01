package database

import (
	"database/sql"
	"encoding/json"
	"time"
)

// CommandHistory 命令历史记录
type CommandHistory struct {
	ID           int64                  `json:"id"`
	CommandID    string                 `json:"command_id"`
	DeviceID     string                 `json:"device_id"`
	Type         string                 `json:"type"`
	Params       map[string]interface{} `json:"params,omitempty"`
	Priority     int                    `json:"priority"`
	Status       string                 `json:"status"`
	CreatedAt    time.Time              `json:"created_at"`
	SentAt       *time.Time             `json:"sent_at,omitempty"`
	ExecutedAt   *time.Time             `json:"executed_at,omitempty"`
	ExpiresAt    time.Time              `json:"expires_at"`
	Result       string                 `json:"result,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
}

// SaveCommandHistory 保存命令历史
func (db *DB) SaveCommandHistory(cmd *CommandHistory) error {
	paramsJSON, _ := json.Marshal(cmd.Params)

	query := `
		INSERT INTO command_history (
			command_id, device_id, type, params, priority, status,
			created_at, sent_at, executed_at, expires_at, result, error_message
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := db.conn.Exec(query,
		cmd.CommandID,
		cmd.DeviceID,
		cmd.Type,
		string(paramsJSON),
		cmd.Priority,
		cmd.Status,
		cmd.CreatedAt,
		cmd.SentAt,
		cmd.ExecutedAt,
		cmd.ExpiresAt,
		cmd.Result,
		cmd.ErrorMessage,
	)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	cmd.ID = id
	return nil
}

// UpdateCommandHistory 更新命令历史
func (db *DB) UpdateCommandHistory(commandID, status, result, errorMsg string, executedAt *time.Time) error {
	query := `
		UPDATE command_history
		SET status = ?, result = ?, error_message = ?, executed_at = ?
		WHERE command_id = ?
	`

	_, err := db.conn.Exec(query, status, result, errorMsg, executedAt, commandID)
	return err
}

// GetCommandHistory 获取命令历史
func (db *DB) GetCommandHistory(commandID string) (*CommandHistory, error) {
	query := `
		SELECT id, command_id, device_id, type, params, priority, status,
			   created_at, sent_at, executed_at, expires_at, result, error_message
		FROM command_history
		WHERE command_id = ?
	`

	var cmd CommandHistory
	var paramsJSON string

	err := db.conn.QueryRow(query, commandID).Scan(
		&cmd.ID,
		&cmd.CommandID,
		&cmd.DeviceID,
		&cmd.Type,
		&paramsJSON,
		&cmd.Priority,
		&cmd.Status,
		&cmd.CreatedAt,
		&cmd.SentAt,
		&cmd.ExecutedAt,
		&cmd.ExpiresAt,
		&cmd.Result,
		&cmd.ErrorMessage,
	)

	if err != nil {
		return nil, err
	}

	if paramsJSON != "" {
		json.Unmarshal([]byte(paramsJSON), &cmd.Params)
	}

	return &cmd, nil
}

// ListCommandHistory 列出命令历史
func (db *DB) ListCommandHistory(deviceID string, status string, limit, offset int) ([]*CommandHistory, int, error) {
	// 构建查询条件
	whereClause := "WHERE 1=1"
	args := []interface{}{}

	if deviceID != "" {
		whereClause += " AND device_id = ?"
		args = append(args, deviceID)
	}

	if status != "" {
		whereClause += " AND status = ?"
		args = append(args, status)
	}

	// 获取总数
	countQuery := "SELECT COUNT(*) FROM command_history " + whereClause
	var total int
	err := db.conn.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 获取列表
	query := `
		SELECT id, command_id, device_id, type, params, priority, status,
			   created_at, sent_at, executed_at, expires_at, result, error_message
		FROM command_history
		` + whereClause + `
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	args = append(args, limit, offset)
	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var commands []*CommandHistory
	for rows.Next() {
		var cmd CommandHistory
		var paramsJSON string

		if err := rows.Scan(
			&cmd.ID,
			&cmd.CommandID,
			&cmd.DeviceID,
			&cmd.Type,
			&paramsJSON,
			&cmd.Priority,
			&cmd.Status,
			&cmd.CreatedAt,
			&cmd.SentAt,
			&cmd.ExecutedAt,
			&cmd.ExpiresAt,
			&cmd.Result,
			&cmd.ErrorMessage,
		); err != nil {
			return nil, 0, err
		}

		if paramsJSON != "" {
			json.Unmarshal([]byte(paramsJSON), &cmd.Params)
		}

		commands = append(commands, &cmd)
	}

	return commands, total, rows.Err()
}

// DeleteCommandHistory 删除命令历史
func (db *DB) DeleteCommandHistory(commandID string) error {
	query := `DELETE FROM command_history WHERE command_id = ?`
	result, err := db.conn.Exec(query, commandID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// CleanupOldCommandHistory 清理旧的命令历史（保留最近N天）
func (db *DB) CleanupOldCommandHistory(days int) (int64, error) {
	query := `
		DELETE FROM command_history
		WHERE created_at < datetime('now', '-' || ? || ' days')
	`

	result, err := db.conn.Exec(query, days)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

// GetCommandStatistics 获取命令统计信息
func (db *DB) GetCommandStatistics(deviceID string, startTime, endTime time.Time) (map[string]interface{}, error) {
	whereClause := "WHERE created_at BETWEEN ? AND ?"
	args := []interface{}{startTime, endTime}

	if deviceID != "" {
		whereClause += " AND device_id = ?"
		args = append(args, deviceID)
	}

	query := `
		SELECT 
			COUNT(*) as total,
			COALESCE(SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END), 0) as success_count,
			COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0) as failed_count,
			COALESCE(SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END), 0) as pending_count,
			COALESCE(SUM(CASE WHEN status = 'expired' THEN 1 ELSE 0 END), 0) as expired_count
		FROM command_history
		` + whereClause

	var stats struct {
		Total        int
		SuccessCount int
		FailedCount  int
		PendingCount int
		ExpiredCount int
	}

	err := db.conn.QueryRow(query, args...).Scan(
		&stats.Total,
		&stats.SuccessCount,
		&stats.FailedCount,
		&stats.PendingCount,
		&stats.ExpiredCount,
	)

	if err != nil {
		return nil, err
	}

	result := map[string]interface{}{
		"total":         stats.Total,
		"success_count": stats.SuccessCount,
		"failed_count":  stats.FailedCount,
		"pending_count": stats.PendingCount,
		"expired_count": stats.ExpiredCount,
	}

	if stats.Total > 0 {
		result["success_rate"] = float64(stats.SuccessCount) / float64(stats.Total) * 100
	} else {
		result["success_rate"] = 0.0
	}

	return result, nil
}
