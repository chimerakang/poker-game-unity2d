package repository

import (
	"context"
	"database/sql"
	"fmt"

	"poker-backend/internal/table/model"
	"github.com/jmoiron/sqlx"
)

// TableRepository 桌子數據訪問接口
type TableRepository interface {
	// 創建桌子
	CreateTable(ctx context.Context, table *model.TableInfo) error

	// 根據ID獲取桌子
	GetTableByID(ctx context.Context, tableID string) (*model.TableInfo, error)

	// 根據狀態獲取桌子列表
	GetTablesByStatus(ctx context.Context, status model.TableStatus) ([]*model.TableInfo, error)

	// 獲取所有可用桌子
	GetAvailableTables(ctx context.Context, filters map[string]interface{}) ([]*model.TableInfo, error)

	// 更新桌子玩家數量
	UpdatePlayerCount(ctx context.Context, tableID string, count int32) error

	// 停用桌子
	DeactivateTable(ctx context.Context, tableID string) error

	// 刪除桌子
	DeleteTable(ctx context.Context, tableID string) error

	// 更新桌子狀態
	UpdateTableStatus(ctx context.Context, tableID string, status model.TableStatus) error
}

// PostgreSQLTableRepository PostgreSQL實現
type PostgreSQLTableRepository struct {
	db *sqlx.DB
}

// NewPostgreSQLTableRepository 創建PostgreSQL repository
func NewPostgreSQLTableRepository(db *sqlx.DB) TableRepository {
	return &PostgreSQLTableRepository{db: db}
}

// CreateTable 創建桌子
func (r *PostgreSQLTableRepository) CreateTable(ctx context.Context, table *model.TableInfo) error {
	query := `
		INSERT INTO tables (table_id, name, max_players, small_blind, big_blind, status, created_by, current_count, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	_, err := r.db.ExecContext(ctx, query,
		table.TableID,
		table.Name,
		table.MaxPlayers,
		table.SmallBlind,
		table.BigBlind,
		table.Status,
		table.CreatedBy,
		table.CurrentCount,
		table.CreatedAt,
		table.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	return nil
}

// GetTableByID 根據ID獲取桌子
func (r *PostgreSQLTableRepository) GetTableByID(ctx context.Context, tableID string) (*model.TableInfo, error) {
	query := `
		SELECT table_id, name, max_players, small_blind, big_blind, status, created_by, current_count, created_at, updated_at
		FROM tables
		WHERE table_id = $1`

	var table model.TableInfo
	err := r.db.GetContext(ctx, &table, query, tableID)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("table not found")
		}
		return nil, fmt.Errorf("failed to get table: %w", err)
	}

	return &table, nil
}

// GetTablesByStatus 根據狀態獲取桌子列表
func (r *PostgreSQLTableRepository) GetTablesByStatus(ctx context.Context, status model.TableStatus) ([]*model.TableInfo, error) {
	query := `
		SELECT table_id, name, max_players, small_blind, big_blind, status, created_by, current_count, created_at, updated_at
		FROM tables
		WHERE status = $1
		ORDER BY created_at DESC`

	var tables []*model.TableInfo
	err := r.db.SelectContext(ctx, &tables, query, status)

	if err != nil {
		return nil, fmt.Errorf("failed to get tables by status: %w", err)
	}

	return tables, nil
}

// GetAvailableTables 獲取所有可用桌子
func (r *PostgreSQLTableRepository) GetAvailableTables(ctx context.Context, filters map[string]interface{}) ([]*model.TableInfo, error) {
	query := `
		SELECT table_id, name, max_players, small_blind, big_blind, status, created_by, current_count, created_at, updated_at
		FROM tables
		WHERE status IN ('waiting', 'active')`

	args := []interface{}{}
	argIndex := 1

	// 動態添加過濾條件
	if maxPlayers, ok := filters["max_players"]; ok {
		query += fmt.Sprintf(" AND max_players = $%d", argIndex)
		args = append(args, maxPlayers)
		argIndex++
	}

	if minBlind, ok := filters["min_blind"]; ok {
		query += fmt.Sprintf(" AND small_blind >= $%d", argIndex)
		args = append(args, minBlind)
		argIndex++
	}

	if maxBlind, ok := filters["max_blind"]; ok {
		query += fmt.Sprintf(" AND small_blind <= $%d", argIndex)
		args = append(args, maxBlind)
		argIndex++
	}

	if onlyAvailable, ok := filters["only_available"].(bool); ok && onlyAvailable {
		query += fmt.Sprintf(" AND current_count < max_players")
	}

	query += " ORDER BY created_at DESC"

	// 分頁
	if page, ok := filters["page"].(int32); ok && page > 0 {
		if pageSize, ok := filters["page_size"].(int32); ok && pageSize > 0 {
			offset := (page - 1) * pageSize
			query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
			args = append(args, pageSize, offset)
		}
	}

	var tables []*model.TableInfo
	err := r.db.SelectContext(ctx, &tables, query, args...)

	if err != nil {
		return nil, fmt.Errorf("failed to get available tables: %w", err)
	}

	return tables, nil
}

// UpdatePlayerCount 更新桌子玩家數量
func (r *PostgreSQLTableRepository) UpdatePlayerCount(ctx context.Context, tableID string, count int32) error {
	query := `
		UPDATE tables
		SET current_count = $1, updated_at = CURRENT_TIMESTAMP
		WHERE table_id = $2`

	result, err := r.db.ExecContext(ctx, query, count, tableID)
	if err != nil {
		return fmt.Errorf("failed to update player count: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("table not found")
	}

	return nil
}

// DeactivateTable 停用桌子
func (r *PostgreSQLTableRepository) DeactivateTable(ctx context.Context, tableID string) error {
	return r.UpdateTableStatus(ctx, tableID, model.TableStatusInactive)
}

// DeleteTable 刪除桌子
func (r *PostgreSQLTableRepository) DeleteTable(ctx context.Context, tableID string) error {
	query := `DELETE FROM tables WHERE table_id = $1`

	result, err := r.db.ExecContext(ctx, query, tableID)
	if err != nil {
		return fmt.Errorf("failed to delete table: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("table not found")
	}

	return nil
}

// UpdateTableStatus 更新桌子狀態
func (r *PostgreSQLTableRepository) UpdateTableStatus(ctx context.Context, tableID string, status model.TableStatus) error {
	query := `
		UPDATE tables
		SET status = $1, updated_at = CURRENT_TIMESTAMP
		WHERE table_id = $2`

	result, err := r.db.ExecContext(ctx, query, status, tableID)
	if err != nil {
		return fmt.Errorf("failed to update table status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("table not found")
	}

	return nil
}

// MockTableRepository 測試用的mock實現
type MockTableRepository struct {
	tables map[string]*model.TableInfo
}

// NewMockTableRepository 創建mock repository
func NewMockTableRepository() TableRepository {
	return &MockTableRepository{
		tables: make(map[string]*model.TableInfo),
	}
}

func (r *MockTableRepository) CreateTable(ctx context.Context, table *model.TableInfo) error {
	r.tables[table.TableID] = table
	return nil
}

func (r *MockTableRepository) GetTableByID(ctx context.Context, tableID string) (*model.TableInfo, error) {
	if table, exists := r.tables[tableID]; exists {
		return table, nil
	}
	return nil, fmt.Errorf("table not found")
}

func (r *MockTableRepository) GetTablesByStatus(ctx context.Context, status model.TableStatus) ([]*model.TableInfo, error) {
	var result []*model.TableInfo
	for _, table := range r.tables {
		if table.Status == status {
			result = append(result, table)
		}
	}
	return result, nil
}

func (r *MockTableRepository) GetAvailableTables(ctx context.Context, filters map[string]interface{}) ([]*model.TableInfo, error) {
	var result []*model.TableInfo
	for _, table := range r.tables {
		if table.Status == model.TableStatusWaiting || table.Status == model.TableStatusActive {
			// 這裡可以添加更多過濾邏輯
			result = append(result, table)
		}
	}
	return result, nil
}

func (r *MockTableRepository) UpdatePlayerCount(ctx context.Context, tableID string, count int32) error {
	if table, exists := r.tables[tableID]; exists {
		table.CurrentCount = count
		return nil
	}
	return fmt.Errorf("table not found")
}

func (r *MockTableRepository) DeactivateTable(ctx context.Context, tableID string) error {
	return r.UpdateTableStatus(ctx, tableID, model.TableStatusInactive)
}

func (r *MockTableRepository) DeleteTable(ctx context.Context, tableID string) error {
	delete(r.tables, tableID)
	return nil
}

func (r *MockTableRepository) UpdateTableStatus(ctx context.Context, tableID string, status model.TableStatus) error {
	if table, exists := r.tables[tableID]; exists {
		table.Status = status
		return nil
	}
	return fmt.Errorf("table not found")
}