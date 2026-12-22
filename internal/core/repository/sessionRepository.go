package repository

import (
	"context"
	"database/sql"
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
	"time"
)

func scanSession(scanner interface {
	Scan(dest ...any) error
}) (*models.Session, error) {
	var session models.Session
	var closedBy sql.NullString
	var closedReason sql.NullString
	var closedAt sql.NullTime
	err := scanner.Scan(
		&session.Id,
		&session.RestaurantId,
		&session.TableId,
		&session.Status,
		&session.PaymentStatus,
		&closedBy,
		&closedReason,
		&session.OpenedAt,
		&closedAt,
		&session.CreatedAt,
		&session.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if closedBy.Valid {
		session.ClosedBy = closedBy.String
	}
	if closedReason.Valid {
		session.ClosedReason = closedReason.String
	}
	if closedAt.Valid {
		session.ClosedAt = &closedAt.Time
	}
	return &session, nil
}

func CreateSession(sessionPayload models.Session) *models.Session {
	context := context.Background()
	transaction, transactionError := db.Client().BeginTx(context, nil)
	if transactionError != nil {
		logger.Error("Error while adding restaurant :: Transaction error :: ", transactionError)
		return nil
	}
	defer transaction.Rollback()
	var tableId int
	selectQuery := "SELECT id from `tables` where id = ? FOR Update"
	queryResultError := transaction.QueryRowContext(context, selectQuery, sessionPayload.TableId).Scan(&tableId)
	if queryResultError == nil {
		logger.Error("Session Repository :: Error while locking session :: ", queryResultError)
		return nil
	}
	existingSession := GetOpenSessionByTableId(sessionPayload.TableId)
	if existingSession != nil {
		logger.Error("Session Repository :: Session already exists :: ", queryResultError)
		transaction.Rollback()
		return existingSession
	}
	now := time.Now().UTC()
	query := `INSERT INTO sessions (id, restaurant_id, table_id, status, payment_status, opened_at, created_at, updated_at)
		VALUES (?, ?, ?, 'open', 'unpaid', ?, ?, ?)`
	result, err := transaction.ExecContext(context, query,
		sessionPayload.Id,
		sessionPayload.RestaurantId,
		sessionPayload.TableId,
		now,
		now,
		now,
	)
	if err != nil {
		logger.Error("Session Repository :: Error while creating session :: ", err)
		return nil
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil || affectedRows == 0 {
		logger.Error("Session Repository :: Error while creating session affectedRows :: ", affectedRowsError)
		return nil
	}
	sessionPayload.Status = "open"
	sessionPayload.PaymentStatus = "unpaid"
	sessionPayload.OpenedAt = now
	sessionPayload.CreatedAt = now
	sessionPayload.UpdatedAt = now
	transaction.Commit()
	return &sessionPayload
}

func GetSessionById(sessionId string) *models.Session {
	if sessionId == "" {
		return nil
	}
	query := `SELECT id, restaurant_id, table_id, status, payment_status, closed_by, closed_reason, opened_at, closed_at, created_at, updated_at
		FROM sessions WHERE id = ? LIMIT 1`
	session, err := scanSession(db.Client().QueryRow(query, sessionId))
	if err != nil {
		logger.Error("Session Repository :: Error while fetching session by id :: ", err)
		return nil
	}
	return session
}

func GetOpenSessionByTableId(tableId string) *models.Session {
	if tableId == "" {
		return nil
	}
	query := `SELECT id, restaurant_id, table_id, status, payment_status, closed_by, closed_reason, opened_at, closed_at, created_at, updated_at
		FROM sessions WHERE table_id = ? AND status = 'open' ORDER BY opened_at DESC LIMIT 1`
	session, err := scanSession(db.Client().QueryRow(query, tableId))
	if err != nil {
		return nil
	}
	return session
}

func ListSessionsByRestaurantId(restaurantId string, status string) []models.Session {
	sessions := []models.Session{}
	if restaurantId == "" {
		return sessions
	}

	var rows *sql.Rows
	var err error
	if status == "" {
		query := `SELECT id, restaurant_id, table_id, status, payment_status, closed_by, closed_reason, opened_at, closed_at, created_at, updated_at
			FROM sessions WHERE restaurant_id = ? ORDER BY opened_at DESC`
		rows, err = db.Client().Query(query, restaurantId)
	} else {
		query := `SELECT id, restaurant_id, table_id, status, payment_status, closed_by, closed_reason, opened_at, closed_at, created_at, updated_at
			FROM sessions WHERE restaurant_id = ? AND status = ? ORDER BY opened_at DESC`
		rows, err = db.Client().Query(query, restaurantId, status)
	}
	if err != nil {
		logger.Error("Session Repository :: Error while listing sessions :: ", err)
		return sessions
	}
	defer rows.Close()

	for rows.Next() {
		session, scanErr := scanSession(rows)
		if scanErr != nil {
			logger.Error("Session Repository :: Error while scanning session :: ", scanErr)
			continue
		}
		sessions = append(sessions, *session)
	}
	return sessions
}

func CloseSession(sessionId string, paymentStatus string, closedReason string, closedBy string) *models.Session {
	if sessionId == "" {
		return nil
	}
	now := time.Now().UTC()
	var closedByValue any
	if closedBy == "" {
		closedByValue = nil
	} else {
		closedByValue = closedBy
	}
	query := `UPDATE sessions
		SET status = 'closed', payment_status = ?, closed_reason = ?, closed_by = ?, closed_at = ?, updated_at = ?
		WHERE id = ? AND status = 'open'`
	result, err := db.Client().Exec(query, paymentStatus, closedReason, closedByValue, now, now, sessionId)
	if err != nil {
		logger.Error("Session Repository :: Error while closing session :: ", err)
		return nil
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil || affectedRows == 0 {
		logger.Error("Session Repository :: No open session closed for id :: ", sessionId)
		return nil
	}
	return GetSessionById(sessionId)
}
