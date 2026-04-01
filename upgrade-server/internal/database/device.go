package database

import (
	"database/sql"
	"encoding/json"
	"time"
	"upgrade-server/internal/device"
)

// SaveDevice 保存或更新设备信息
func (db *DB) SaveDevice(dev *device.DeviceInfo) error {
	// 序列化 JSON 字段
	hardwareInfo, _ := json.Marshal(dev.HardwareInfo)
	osInfo, _ := json.Marshal(dev.OSInfo)
	networkInfo, _ := json.Marshal(dev.NetworkInfo)
	upgradeHistory, _ := json.Marshal(dev.UpgradeHistory)

	query := `
		INSERT INTO devices (
			device_id, product_id, group_id, device_name,
			current_version, current_partition, status, ip_address,
			last_heartbeat, boot_time, uptime, registered_at,
			hardware_info, os_info, network_info, upgrade_history
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(device_id) DO UPDATE SET
			product_id = excluded.product_id,
			group_id = excluded.group_id,
			device_name = excluded.device_name,
			current_version = excluded.current_version,
			current_partition = excluded.current_partition,
			status = excluded.status,
			ip_address = excluded.ip_address,
			last_heartbeat = excluded.last_heartbeat,
			boot_time = excluded.boot_time,
			uptime = excluded.uptime,
			hardware_info = excluded.hardware_info,
			os_info = excluded.os_info,
			network_info = excluded.network_info,
			upgrade_history = excluded.upgrade_history,
			updated_at = CURRENT_TIMESTAMP
	`

	_, err := db.conn.Exec(query,
		dev.DeviceID,
		dev.ProductID,
		dev.GroupID,
		dev.DeviceName,
		dev.CurrentVersion,
		dev.CurrentPartition,
		dev.Status,
		dev.IPAddress,
		dev.LastHeartbeat,
		dev.BootTime,
		dev.Uptime,
		dev.RegisteredAt,
		string(hardwareInfo),
		string(osInfo),
		string(networkInfo),
		string(upgradeHistory),
	)
	return err
}

// GetDevice 获取设备信息
func (db *DB) GetDevice(deviceID string) (*device.DeviceInfo, error) {
	query := `
		SELECT device_id, product_id, group_id, device_name,
			current_version, current_partition, status, ip_address,
			last_heartbeat, boot_time, uptime, registered_at,
			hardware_info, os_info, network_info, upgrade_history
		FROM devices
		WHERE device_id = ?
	`

	var dev device.DeviceInfo
	var hardwareInfo, osInfo, networkInfo, upgradeHistory sql.NullString
	var bootTime sql.NullTime
	var groupID, deviceName, ipAddress sql.NullString

	err := db.conn.QueryRow(query, deviceID).Scan(
		&dev.DeviceID,
		&dev.ProductID,
		&groupID,
		&deviceName,
		&dev.CurrentVersion,
		&dev.CurrentPartition,
		&dev.Status,
		&ipAddress,
		&dev.LastHeartbeat,
		&bootTime,
		&dev.Uptime,
		&dev.RegisteredAt,
		&hardwareInfo,
		&osInfo,
		&networkInfo,
		&upgradeHistory,
	)

	if err != nil {
		return nil, err
	}

	// 处理可空字段
	if groupID.Valid {
		dev.GroupID = groupID.String
	}
	if deviceName.Valid {
		dev.DeviceName = deviceName.String
	}
	if ipAddress.Valid {
		dev.IPAddress = ipAddress.String
	}
	if bootTime.Valid {
		dev.BootTime = bootTime.Time
	}

	// 反序列化 JSON 字段
	if hardwareInfo.Valid && hardwareInfo.String != "" {
		json.Unmarshal([]byte(hardwareInfo.String), &dev.HardwareInfo)
	}
	if osInfo.Valid && osInfo.String != "" {
		json.Unmarshal([]byte(osInfo.String), &dev.OSInfo)
	}
	if networkInfo.Valid && networkInfo.String != "" {
		json.Unmarshal([]byte(networkInfo.String), &dev.NetworkInfo)
	}
	if upgradeHistory.Valid && upgradeHistory.String != "" {
		json.Unmarshal([]byte(upgradeHistory.String), &dev.UpgradeHistory)
	}

	return &dev, nil
}

// ListDevices 列出所有设备
func (db *DB) ListDevices(productID string, status string) ([]*device.DeviceInfo, error) {
	query := `
		SELECT device_id, product_id, group_id, device_name,
			current_version, current_partition, status, ip_address,
			last_heartbeat, boot_time, uptime, registered_at,
			hardware_info, os_info, network_info, upgrade_history
		FROM devices
		WHERE 1=1
	`
	args := []interface{}{}

	if productID != "" {
		query += " AND product_id = ?"
		args = append(args, productID)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}

	query += " ORDER BY last_heartbeat DESC"

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []*device.DeviceInfo
	for rows.Next() {
		var dev device.DeviceInfo
		var hardwareInfo, osInfo, networkInfo, upgradeHistory sql.NullString
		var bootTime sql.NullTime
		var groupID, deviceName, ipAddress sql.NullString

		if err := rows.Scan(
			&dev.DeviceID,
			&dev.ProductID,
			&groupID,
			&deviceName,
			&dev.CurrentVersion,
			&dev.CurrentPartition,
			&dev.Status,
			&ipAddress,
			&dev.LastHeartbeat,
			&bootTime,
			&dev.Uptime,
			&dev.RegisteredAt,
			&hardwareInfo,
			&osInfo,
			&networkInfo,
			&upgradeHistory,
		); err != nil {
			return nil, err
		}

		// 处理可空字段
		if groupID.Valid {
			dev.GroupID = groupID.String
		}
		if deviceName.Valid {
			dev.DeviceName = deviceName.String
		}
		if ipAddress.Valid {
			dev.IPAddress = ipAddress.String
		}
		if bootTime.Valid {
			dev.BootTime = bootTime.Time
		}

		// 反序列化 JSON 字段
		if hardwareInfo.Valid && hardwareInfo.String != "" {
			json.Unmarshal([]byte(hardwareInfo.String), &dev.HardwareInfo)
		}
		if osInfo.Valid && osInfo.String != "" {
			json.Unmarshal([]byte(osInfo.String), &dev.OSInfo)
		}
		if networkInfo.Valid && networkInfo.String != "" {
			json.Unmarshal([]byte(networkInfo.String), &dev.NetworkInfo)
		}
		if upgradeHistory.Valid && upgradeHistory.String != "" {
			json.Unmarshal([]byte(upgradeHistory.String), &dev.UpgradeHistory)
		}

		devices = append(devices, &dev)
	}

	return devices, rows.Err()
}

// DeleteDevice 删除设备
func (db *DB) DeleteDevice(deviceID string) error {
	query := `DELETE FROM devices WHERE device_id = ?`
	result, err := db.conn.Exec(query, deviceID)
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

// UpdateDeviceStatus 更新设备状态
func (db *DB) UpdateDeviceStatus(deviceID, status string) error {
	query := `
		UPDATE devices
		SET status = ?, updated_at = CURRENT_TIMESTAMP
		WHERE device_id = ?
	`
	_, err := db.conn.Exec(query, status, deviceID)
	return err
}

// UpdateDeviceHeartbeat 更新设备心跳时间
func (db *DB) UpdateDeviceHeartbeat(deviceID string, req *device.HeartbeatRequest) error {
	query := `
		UPDATE devices
		SET current_version = ?,
			current_partition = ?,
			status = ?,
			ip_address = ?,
			last_heartbeat = ?,
			uptime = ?,
			updated_at = CURRENT_TIMESTAMP
		WHERE device_id = ?
	`
	_, err := db.conn.Exec(query,
		req.CurrentVersion,
		req.CurrentPartition,
		req.Status,
		req.IPAddress,
		time.Now(),
		req.Uptime,
		deviceID,
	)
	return err
}

// GetDevicesByProductID 根据产品ID获取设备列表
func (db *DB) GetDevicesByProductID(productID string) ([]*device.DeviceInfo, error) {
	return db.ListDevices(productID, "")
}

// GetOfflineDevices 获取离线设备列表
func (db *DB) GetOfflineDevices(timeout time.Duration) ([]*device.DeviceInfo, error) {
	query := `
		SELECT device_id, product_id, group_id, device_name,
			current_version, current_partition, status, ip_address,
			last_heartbeat, boot_time, uptime, registered_at,
			hardware_info, os_info, network_info, upgrade_history
		FROM devices
		WHERE last_heartbeat < ?
		ORDER BY last_heartbeat DESC
	`

	cutoffTime := time.Now().Add(-timeout)
	rows, err := db.conn.Query(query, cutoffTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var devices []*device.DeviceInfo
	for rows.Next() {
		var dev device.DeviceInfo
		var hardwareInfo, osInfo, networkInfo, upgradeHistory sql.NullString
		var bootTime sql.NullTime
		var groupID, deviceName, ipAddress sql.NullString

		if err := rows.Scan(
			&dev.DeviceID,
			&dev.ProductID,
			&groupID,
			&deviceName,
			&dev.CurrentVersion,
			&dev.CurrentPartition,
			&dev.Status,
			&ipAddress,
			&dev.LastHeartbeat,
			&bootTime,
			&dev.Uptime,
			&dev.RegisteredAt,
			&hardwareInfo,
			&osInfo,
			&networkInfo,
			&upgradeHistory,
		); err != nil {
			return nil, err
		}

		// 处理可空字段
		if groupID.Valid {
			dev.GroupID = groupID.String
		}
		if deviceName.Valid {
			dev.DeviceName = deviceName.String
		}
		if ipAddress.Valid {
			dev.IPAddress = ipAddress.String
		}
		if bootTime.Valid {
			dev.BootTime = bootTime.Time
		}

		// 反序列化 JSON 字段
		if hardwareInfo.Valid && hardwareInfo.String != "" {
			json.Unmarshal([]byte(hardwareInfo.String), &dev.HardwareInfo)
		}
		if osInfo.Valid && osInfo.String != "" {
			json.Unmarshal([]byte(osInfo.String), &dev.OSInfo)
		}
		if networkInfo.Valid && networkInfo.String != "" {
			json.Unmarshal([]byte(networkInfo.String), &dev.NetworkInfo)
		}
		if upgradeHistory.Valid && upgradeHistory.String != "" {
			json.Unmarshal([]byte(upgradeHistory.String), &dev.UpgradeHistory)
		}

		devices = append(devices, &dev)
	}

	return devices, rows.Err()
}
