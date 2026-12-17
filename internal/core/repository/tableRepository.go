package repository

import (
	"database/sql"
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
	"time"
)

func AddTable(tablePayload models.Table) *models.Table {
	var createdBy any
	if tablePayload.CreatedBy == "" {
		createdBy = nil
	} else {
		createdBy = tablePayload.CreatedBy
	}
	var updatedBy any
	if tablePayload.UpdatedBy == "" {
		updatedBy = nil
	} else {
		updatedBy = tablePayload.UpdatedBy
	}

	now := time.Now().UTC()
	query := "INSERT INTO `tables` (id, restaurant_id, table_number, qr_token, is_active, created_by, updated_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)"
	result, err := db.Client().Exec(query,
		tablePayload.Id,
		tablePayload.RestaurantId,
		tablePayload.TableNumber,
		tablePayload.QrToken,
		tablePayload.IsActive,
		createdBy,
		updatedBy,
		now,
		now,
	)
	if err != nil {
		logger.Error("Table Repository :: Error while adding table :: ", err)
		return nil
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil || affectedRows == 0 {
		logger.Error("Table Repository :: Error while adding table affectedRows :: ", affectedRowsError)
		return nil
	}
	tablePayload.CreatedAt = now
	tablePayload.UpdatedAt = now
	return &tablePayload
}

func UpdateTable(tablePayload models.Table) *models.Table {
	var updatedBy any
	if tablePayload.UpdatedBy == "" {
		updatedBy = nil
	} else {
		updatedBy = tablePayload.UpdatedBy
	}
	now := time.Now().UTC()
	query := "UPDATE `tables` SET table_number = ?, is_active = ?, updated_by = ?, updated_at = ? WHERE id = ? AND restaurant_id = ?"
	result, err := db.Client().Exec(query,
		tablePayload.TableNumber,
		tablePayload.IsActive,
		updatedBy,
		now,
		tablePayload.Id,
		tablePayload.RestaurantId,
	)
	if err != nil {
		logger.Error("Table Repository :: Error while updating table :: ", err)
		return nil
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil {
		logger.Error("Table Repository :: Error while updating table affectedRows :: ", affectedRowsError)
		return nil
	}
	if affectedRows == 0 {
		logger.Error("Table Repository :: No table updated for id :: ", tablePayload.Id)
		return nil
	}
	tablePayload.UpdatedAt = now
	return &tablePayload
}

func GetTableByQrToken(qrToken string) *models.Table {
	if qrToken == "" {
		return nil
	}
	query := "SELECT id, restaurant_id, table_number, qr_token, is_active, created_by, updated_by, created_at, updated_at FROM `tables` WHERE qr_token = ? LIMIT 1"
	var table models.Table
	var createdBy sql.NullString
	var updatedBy sql.NullString
	err := db.Client().QueryRow(query, qrToken).Scan(
		&table.Id,
		&table.RestaurantId,
		&table.TableNumber,
		&table.QrToken,
		&table.IsActive,
		&createdBy,
		&updatedBy,
		&table.CreatedAt,
		&table.UpdatedAt,
	)
	if err != nil {
		logger.Error("Table Repository :: Error while fetching table by qr_token :: ", err)
		return nil
	}
	if createdBy.Valid {
		table.CreatedBy = createdBy.String
	}
	if updatedBy.Valid {
		table.UpdatedBy = updatedBy.String
	}
	return &table
}

func GetTableById(tableId string) *models.Table {
	if tableId == "" {
		return nil
	}
	query := "SELECT id, restaurant_id, table_number, qr_token, is_active, created_by, updated_by, created_at, updated_at FROM `tables` WHERE id = ? LIMIT 1"
	var table models.Table
	var createdBy sql.NullString
	var updatedBy sql.NullString
	err := db.Client().QueryRow(query, tableId).Scan(
		&table.Id,
		&table.RestaurantId,
		&table.TableNumber,
		&table.QrToken,
		&table.IsActive,
		&createdBy,
		&updatedBy,
		&table.CreatedAt,
		&table.UpdatedAt,
	)
	if err != nil {
		logger.Error("Table Repository :: Error while fetching table by id :: ", err)
		return nil
	}
	if createdBy.Valid {
		table.CreatedBy = createdBy.String
	}
	if updatedBy.Valid {
		table.UpdatedBy = updatedBy.String
	}
	return &table
}

func CountTablesByRestaurantId(restaurantId string) int {
	if restaurantId == "" {
		return 0
	}
	query := "SELECT COUNT(*) FROM `tables` WHERE restaurant_id = ?"
	var count int
	err := db.Client().QueryRow(query, restaurantId).Scan(&count)
	if err != nil {
		logger.Error("Table Repository :: Error while counting tables :: ", err)
		return 0
	}
	return count
}

func ListTablesByRestaurantId(restaurantId string) []models.Table {
	tables := []models.Table{}
	if restaurantId == "" {
		return tables
	}
	query := "SELECT id, restaurant_id, table_number, qr_token, is_active, created_by, updated_by, created_at, updated_at FROM `tables` WHERE restaurant_id = ? ORDER BY table_number ASC"
	rows, err := db.Client().Query(query, restaurantId)
	if err != nil {
		logger.Error("Table Repository :: Error while listing tables :: ", err)
		return tables
	}
	defer rows.Close()

	for rows.Next() {
		var table models.Table
		var createdBy sql.NullString
		var updatedBy sql.NullString
		scanErr := rows.Scan(
			&table.Id,
			&table.RestaurantId,
			&table.TableNumber,
			&table.QrToken,
			&table.IsActive,
			&createdBy,
			&updatedBy,
			&table.CreatedAt,
			&table.UpdatedAt,
		)
		if scanErr != nil {
			logger.Error("Table Repository :: Error while scanning table :: ", scanErr)
			continue
		}
		if createdBy.Valid {
			table.CreatedBy = createdBy.String
		}
		if updatedBy.Valid {
			table.UpdatedBy = updatedBy.String
		}
		tables = append(tables, table)
	}
	return tables
}
