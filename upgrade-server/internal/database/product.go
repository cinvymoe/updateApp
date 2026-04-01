package database

import (
	"database/sql"
	"time"
)

// Product 产品模型
type Product struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Version     string    `json:"version"`
	Enabled     bool      `json:"enabled"`
	AutoUpgrade bool      `json:"auto_upgrade"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// GetID 实现接口方法
func (p *Product) GetID() string {
	return p.ID
}

// IsEnabled 实现接口方法
func (p *Product) IsEnabled() bool {
	return p.Enabled
}

// ProductVersion 产品版本模型
type ProductVersion struct {
	ID           int64     `json:"id"`
	ProductID    string    `json:"product_id"`
	Version      string    `json:"version"`
	FilePath     string    `json:"file_path"`
	FileSize     int64     `json:"file_size"`
	Checksum     string    `json:"checksum"`
	ReleaseNotes string    `json:"release_notes"`
	CreatedAt    time.Time `json:"created_at"`
}

// CreateProduct 创建产品
func (db *DB) CreateProduct(product *Product) error {
	query := `
		INSERT INTO products (id, name, description, version, enabled, auto_upgrade)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	_, err := db.conn.Exec(query,
		product.ID,
		product.Name,
		product.Description,
		product.Version,
		boolToInt(product.Enabled),
		boolToInt(product.AutoUpgrade),
	)
	return err
}

// GetProduct 获取产品
func (db *DB) GetProduct(id string) (*Product, error) {
	query := `
		SELECT id, name, description, version, enabled, auto_upgrade, created_at, updated_at
		FROM products
		WHERE id = ?
	`
	var product Product
	var enabled, autoUpgrade int
	err := db.conn.QueryRow(query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Version,
		&enabled,
		&autoUpgrade,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	product.Enabled = intToBool(enabled)
	product.AutoUpgrade = intToBool(autoUpgrade)
	return &product, nil
}

// ListProducts 列出所有产品
func (db *DB) ListProducts(enabledOnly bool) ([]*Product, error) {
	query := `
		SELECT id, name, description, version, enabled, auto_upgrade, created_at, updated_at
		FROM products
	`
	if enabledOnly {
		query += " WHERE enabled = 1"
	}
	query += " ORDER BY created_at DESC"

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*Product
	for rows.Next() {
		var product Product
		var enabled, autoUpgrade int
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Version,
			&enabled,
			&autoUpgrade,
			&product.CreatedAt,
			&product.UpdatedAt,
		); err != nil {
			return nil, err
		}
		product.Enabled = intToBool(enabled)
		product.AutoUpgrade = intToBool(autoUpgrade)
		products = append(products, &product)
	}
	return products, rows.Err()
}

// UpdateProduct 更新产品
func (db *DB) UpdateProduct(product *Product) error {
	query := `
		UPDATE products
		SET name = ?, description = ?, version = ?, enabled = ?, auto_upgrade = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`
	result, err := db.conn.Exec(query,
		product.Name,
		product.Description,
		product.Version,
		boolToInt(product.Enabled),
		boolToInt(product.AutoUpgrade),
		product.ID,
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

// DeleteProduct 删除产品
func (db *DB) DeleteProduct(id string) error {
	query := `DELETE FROM products WHERE id = ?`
	result, err := db.conn.Exec(query, id)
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

// CreateProductVersion 创建产品版本
func (db *DB) CreateProductVersion(version *ProductVersion) error {
	query := `
		INSERT INTO product_versions (product_id, version, file_path, file_size, checksum, release_notes)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	result, err := db.conn.Exec(query,
		version.ProductID,
		version.Version,
		version.FilePath,
		version.FileSize,
		version.Checksum,
		version.ReleaseNotes,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	version.ID = id
	return nil
}

// GetProductVersion 获取产品版本
func (db *DB) GetProductVersion(productID, version string) (*ProductVersion, error) {
	query := `
		SELECT id, product_id, version, file_path, file_size, checksum, release_notes, created_at
		FROM product_versions
		WHERE product_id = ? AND version = ?
	`
	var pv ProductVersion
	err := db.conn.QueryRow(query, productID, version).Scan(
		&pv.ID,
		&pv.ProductID,
		&pv.Version,
		&pv.FilePath,
		&pv.FileSize,
		&pv.Checksum,
		&pv.ReleaseNotes,
		&pv.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &pv, nil
}

// ListProductVersions 列出产品的所有版本
func (db *DB) ListProductVersions(productID string) ([]*ProductVersion, error) {
	query := `
		SELECT id, product_id, version, file_path, file_size, checksum, release_notes, created_at
		FROM product_versions
		WHERE product_id = ?
		ORDER BY created_at DESC
	`
	rows, err := db.conn.Query(query, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []*ProductVersion
	for rows.Next() {
		var pv ProductVersion
		if err := rows.Scan(
			&pv.ID,
			&pv.ProductID,
			&pv.Version,
			&pv.FilePath,
			&pv.FileSize,
			&pv.Checksum,
			&pv.ReleaseNotes,
			&pv.CreatedAt,
		); err != nil {
			return nil, err
		}
		versions = append(versions, &pv)
	}
	return versions, rows.Err()
}

// DeleteProductVersion 删除产品版本
func (db *DB) DeleteProductVersion(productID, version string) error {
	query := `DELETE FROM product_versions WHERE product_id = ? AND version = ?`
	result, err := db.conn.Exec(query, productID, version)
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

// Helper functions
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func intToBool(i int) bool {
	return i != 0
}

// ProductAdapter 产品适配器，用于实现设备管理器的接口
type ProductAdapter struct {
	*Product
}

// GetID 实现接口
func (pa *ProductAdapter) GetID() string {
	return pa.ID
}

// IsEnabled 实现接口
func (pa *ProductAdapter) IsEnabled() bool {
	return pa.Enabled
}

// GetProductForDevice 为设备管理器提供产品信息
func (db *DB) GetProductForDevice(id string) (interface{ GetID() string; IsEnabled() bool }, error) {
	product, err := db.GetProduct(id)
	if err != nil {
		return nil, err
	}
	return &ProductAdapter{Product: product}, nil
}

// ProductWithLatestVersion 产品信息附带最新版本
type ProductWithLatestVersion struct {
	*Product
	LatestVersion      string    `json:"latest_version,omitempty"`
	LatestVersionSize  int64     `json:"latest_version_size,omitempty"`
	LatestReleaseNotes string    `json:"latest_release_notes,omitempty"`
	LatestCreatedAt    *time.Time `json:"latest_version_created_at,omitempty"`
}

// ListProductsWithLatestVersion 列出产品并附带最新版本信息
func (db *DB) ListProductsWithLatestVersion(enabledOnly bool) ([]*ProductWithLatestVersion, error) {
	query := `
		SELECT p.id, p.name, p.description, p.version, p.enabled, p.auto_upgrade, p.created_at, p.updated_at,
		       pv.version, pv.file_size, pv.release_notes, pv.created_at
		FROM products p
		LEFT JOIN product_versions pv ON pv.id = (
			SELECT id FROM product_versions
			WHERE product_id = p.id
			ORDER BY created_at DESC
			LIMIT 1
		)
	`
	if enabledOnly {
		query += " WHERE p.enabled = 1"
	}
	query += " ORDER BY p.created_at DESC"

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*ProductWithLatestVersion
	for rows.Next() {
		var p Product
		var enabled, autoUpgrade int
		var lvVersion, lvReleaseNotes sql.NullString
		var lvSize sql.NullInt64
		var lvCreatedAt sql.NullTime

		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Version, &enabled, &autoUpgrade, &p.CreatedAt, &p.UpdatedAt,
			&lvVersion, &lvSize, &lvReleaseNotes, &lvCreatedAt,
		); err != nil {
			return nil, err
		}
		p.Enabled = intToBool(enabled)
		p.AutoUpgrade = intToBool(autoUpgrade)

		item := &ProductWithLatestVersion{Product: &p}
		if lvVersion.Valid {
			item.LatestVersion = lvVersion.String
		}
		if lvSize.Valid {
			item.LatestVersionSize = lvSize.Int64
		}
		if lvReleaseNotes.Valid {
			item.LatestReleaseNotes = lvReleaseNotes.String
		}
		if lvCreatedAt.Valid {
			t := lvCreatedAt.Time
			item.LatestCreatedAt = &t
		}
		results = append(results, item)
	}
	return results, rows.Err()
}
