package database

import (
	"database/sql"
	"time"
)

// DeviceGroup 设备分组模型
type DeviceGroup struct {
	GroupID       string    `json:"group_id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	ProductID     string    `json:"product_id"`
	TargetVersion string    `json:"target_version"`
	AutoUpgrade   bool      `json:"auto_upgrade"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Devices       []string  `json:"devices,omitempty"`
}

// CreateDeviceGroup 创建设备分组
func (db *DB) CreateDeviceGroup(group *DeviceGroup) error {
	query := `
		INSERT INTO device_groups (group_id, name, description, product_id, target_version, auto_upgrade)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err := db.conn.Exec(query,
		group.GroupID,
		group.Name,
		group.Description,
		group.ProductID,
		group.TargetVersion,
		boolToInt(group.AutoUpgrade),
	)
	return err
}

// GetDeviceGroup 获取设备分组
func (db *DB) GetDeviceGroup(groupID string) (*DeviceGroup, error) {
	query := `
		SELECT group_id, name, description, product_id, target_version, auto_upgrade, created_at, updated_at
		FROM device_groups
		WHERE group_id = ?
	`
	var group DeviceGroup
	var autoUpgrade int
	err := db.conn.QueryRow(query, groupID).Scan(
		&group.GroupID,
		&group.Name,
		&group.Description,
		&group.ProductID,
		&group.TargetVersion,
		&autoUpgrade,
		&group.CreatedAt,
		&group.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	group.AutoUpgrade = intToBool(autoUpgrade)

	// 获取分组成员
	devices, err := db.GetDeviceGroupMembers(groupID)
	if err != nil {
		return nil, err
	}
	group.Devices = devices

	return &group, nil
}

// ListDeviceGroups 列出所有设备分组
func (db *DB) ListDeviceGroups() ([]*DeviceGroup, error) {
	query := `
		SELECT group_id, name, description, product_id, target_version, auto_upgrade, created_at, updated_at
		FROM device_groups
		ORDER BY created_at DESC
	`
	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []*DeviceGroup
	for rows.Next() {
		var group DeviceGroup
		var autoUpgrade int
		if err := rows.Scan(
			&group.GroupID,
			&group.Name,
			&group.Description,
			&group.ProductID,
			&group.TargetVersion,
			&autoUpgrade,
			&group.CreatedAt,
			&group.UpdatedAt,
		); err != nil {
			return nil, err
		}
		group.AutoUpgrade = intToBool(autoUpgrade)

		// 获取分组成员
		devices, err := db.GetDeviceGroupMembers(group.GroupID)
		if err != nil {
			return nil, err
		}
		group.Devices = devices

		groups = append(groups, &group)
	}
	return groups, rows.Err()
}

// UpdateDeviceGroup 更新设备分组
func (db *DB) UpdateDeviceGroup(group *DeviceGroup) error {
	query := `
		UPDATE device_groups
		SET name = ?, description = ?, product_id = ?, target_version = ?, auto_upgrade = ?, updated_at = CURRENT_TIMESTAMP
		WHERE group_id = ?
	`
	result, err := db.conn.Exec(query,
		group.Name,
		group.Description,
		group.ProductID,
		group.TargetVersion,
		boolToInt(group.AutoUpgrade),
		group.GroupID,
	)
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

// DeleteDeviceGroup 删除设备分组
func (db *DB) DeleteDeviceGroup(groupID string) error {
	query := `DELETE FROM device_groups WHERE group_id = ?`
	result, err := db.conn.Exec(query, groupID)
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

// AddDeviceToGroup 添加设备到分组
func (db *DB) AddDeviceToGroup(groupID, deviceID string) error {
	query := `
		INSERT INTO device_group_members (group_id, device_id)
		VALUES (?, ?)
	`
	_, err := db.conn.Exec(query, groupID, deviceID)
	return err
}

// RemoveDeviceFromGroup 从分组移除设备
func (db *DB) RemoveDeviceFromGroup(groupID, deviceID string) error {
	query := `DELETE FROM device_group_members WHERE group_id = ? AND device_id = ?`
	result, err := db.conn.Exec(query, groupID, deviceID)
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

// GetDeviceGroupMembers 获取分组成员列表
func (db *DB) GetDeviceGroupMembers(groupID string) ([]string, error) {
	query := `
		SELECT device_id
		FROM device_group_members
		WHERE group_id = ?
		ORDER BY added_at
	`
	rows, err := db.conn.Query(query, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []string
	for rows.Next() {
		var deviceID string
		if err := rows.Scan(&deviceID); err != nil {
			return nil, err
		}
		devices = append(devices, deviceID)
	}
	return devices, rows.Err()
}

// GetDeviceGroupByDevice 根据设备ID获取分组
func (db *DB) GetDeviceGroupByDevice(deviceID string) (*DeviceGroup, error) {
	query := `
		SELECT dg.group_id, dg.name, dg.description, dg.product_id, dg.target_version, dg.auto_upgrade, dg.created_at, dg.updated_at
		FROM device_groups dg
		INNER JOIN device_group_members dgm ON dg.group_id = dgm.group_id
		WHERE dgm.device_id = ?
		LIMIT 1
	`
	var group DeviceGroup
	var autoUpgrade int
	err := db.conn.QueryRow(query, deviceID).Scan(
		&group.GroupID,
		&group.Name,
		&group.Description,
		&group.ProductID,
		&group.TargetVersion,
		&autoUpgrade,
		&group.CreatedAt,
		&group.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	group.AutoUpgrade = intToBool(autoUpgrade)
	return &group, nil
}

// AddDevicesToGroup 批量添加设备到分组
func (db *DB) AddDevicesToGroup(groupID string, deviceIDs []string) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO device_group_members (group_id, device_id) VALUES (?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, deviceID := range deviceIDs {
		if _, err := stmt.Exec(groupID, deviceID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RemoveDevicesFromGroup 批量从分组移除设备
func (db *DB) RemoveDevicesFromGroup(groupID string, deviceIDs []string) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`DELETE FROM device_group_members WHERE group_id = ? AND device_id = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, deviceID := range deviceIDs {
		if _, err := stmt.Exec(groupID, deviceID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SetGroupDevices 设置分组设备（全量替换）
func (db *DB) SetGroupDevices(groupID string, deviceIDs []string) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM device_group_members WHERE group_id = ?`, groupID); err != nil {
		return err
	}

	stmt, err := tx.Prepare(`INSERT INTO device_group_members (group_id, device_id) VALUES (?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, deviceID := range deviceIDs {
		if _, err := stmt.Exec(groupID, deviceID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListDeviceGroupsByProduct 按产品ID列出分组
func (db *DB) ListDeviceGroupsByProduct(productID string) ([]*DeviceGroup, error) {
	query := `
		SELECT group_id, name, description, product_id, target_version, auto_upgrade, created_at, updated_at
		FROM device_groups
		WHERE product_id = ?
		ORDER BY created_at DESC
	`
	rows, err := db.conn.Query(query, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []*DeviceGroup
	for rows.Next() {
		var group DeviceGroup
		var autoUpgrade int
		if err := rows.Scan(
			&group.GroupID, &group.Name, &group.Description, &group.ProductID,
			&group.TargetVersion, &autoUpgrade, &group.CreatedAt, &group.UpdatedAt,
		); err != nil {
			return nil, err
		}
		group.AutoUpgrade = intToBool(autoUpgrade)
		devices, _ := db.GetDeviceGroupMembers(group.GroupID)
		group.Devices = devices
		groups = append(groups, &group)
	}
	return groups, rows.Err()
}
