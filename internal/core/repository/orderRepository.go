package repository

import (
	"database/sql"
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
	"time"

	"github.com/google/uuid"
)

func GetNextTicketNumber(restaurantId string) int {
	query := "SELECT COALESCE(MAX(ticket_number), 0) + 1 FROM orders WHERE restaurant_id = ?"
	var ticketNumber int
	err := db.Client().QueryRow(query, restaurantId).Scan(&ticketNumber)
	if err != nil {
		logger.Error("Order Repository :: Error while fetching next ticket number :: ", err)
		return 1
	}
	return ticketNumber
}

func CreateOrderWithItems(orderPayload models.Order, items []models.OrderItem) *models.Order {
	tx, err := db.Client().Begin()
	if err != nil {
		logger.Error("Order Repository :: Error starting transaction :: ", err)
		return nil
	}

	now := time.Now().UTC()
	var notes any
	if orderPayload.Notes == "" {
		notes = nil
	} else {
		notes = orderPayload.Notes
	}

	orderQuery := `INSERT INTO orders
		(id, restaurant_id, table_id, session_id, ticket_number, status, subtotal_cents, tax_cents, total_cents, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 'pending', ?, ?, ?, ?, ?, ?)`
	_, orderErr := tx.Exec(orderQuery,
		orderPayload.Id,
		orderPayload.RestaurantId,
		orderPayload.TableId,
		orderPayload.SessionId,
		orderPayload.TicketNumber,
		orderPayload.SubtotalCents,
		orderPayload.TaxCents,
		orderPayload.TotalCents,
		notes,
		now,
		now,
	)
	if orderErr != nil {
		_ = tx.Rollback()
		logger.Error("Order Repository :: Error while creating order :: ", orderErr)
		return nil
	}

	itemQuery := `INSERT INTO order_items (id, order_id, dish_id, dish_name_snapshot, unit_price_cents, quantity)
		VALUES (?, ?, ?, ?, ?, ?)`
	createdItems := []models.OrderItem{}
	for _, item := range items {
		item.Id = uuid.New().String()
		item.OrderId = orderPayload.Id
		var dishId any
		if item.DishId == "" {
			dishId = nil
		} else {
			dishId = item.DishId
		}
		_, itemErr := tx.Exec(itemQuery, item.Id, item.OrderId, dishId, item.DishNameSnapshot, item.UnitPriceCents, item.Quantity)
		if itemErr != nil {
			_ = tx.Rollback()
			logger.Error("Order Repository :: Error while creating order item :: ", itemErr)
			return nil
		}
		createdItems = append(createdItems, item)
	}

	if commitErr := tx.Commit(); commitErr != nil {
		logger.Error("Order Repository :: Error committing order transaction :: ", commitErr)
		return nil
	}

	orderPayload.Status = "pending"
	orderPayload.CreatedAt = now
	orderPayload.UpdatedAt = now
	orderPayload.Items = createdItems
	return &orderPayload
}

func ListOrderItemsByOrderId(orderId string) []models.OrderItem {
	items := []models.OrderItem{}
	if orderId == "" {
		return items
	}
	query := `SELECT id, order_id, dish_id, dish_name_snapshot, unit_price_cents, quantity FROM order_items WHERE order_id = ?`
	rows, err := db.Client().Query(query, orderId)
	if err != nil {
		logger.Error("Order Repository :: Error while listing order items :: ", err)
		return items
	}
	defer rows.Close()

	for rows.Next() {
		var item models.OrderItem
		var dishId sql.NullString
		scanErr := rows.Scan(&item.Id, &item.OrderId, &dishId, &item.DishNameSnapshot, &item.UnitPriceCents, &item.Quantity)
		if scanErr != nil {
			logger.Error("Order Repository :: Error while scanning order item :: ", scanErr)
			continue
		}
		if dishId.Valid {
			item.DishId = dishId.String
		}
		items = append(items, item)
	}
	return items
}

func scanOrder(scanner interface {
	Scan(dest ...any) error
}, withTableNumber bool) (*models.Order, error) {
	var order models.Order
	var notes sql.NullString
	var statusUpdatedBy sql.NullString
	var tableNumber sql.NullString

	dest := []any{
		&order.Id,
		&order.RestaurantId,
		&order.TableId,
		&order.SessionId,
		&order.TicketNumber,
		&order.Status,
		&order.SubtotalCents,
		&order.TaxCents,
		&order.TotalCents,
		&notes,
		&statusUpdatedBy,
		&order.CreatedAt,
		&order.UpdatedAt,
	}
	if withTableNumber {
		dest = append(dest, &tableNumber)
	}

	err := scanner.Scan(dest...)
	if err != nil {
		return nil, err
	}
	if notes.Valid {
		order.Notes = notes.String
	}
	if statusUpdatedBy.Valid {
		order.StatusUpdatedBy = statusUpdatedBy.String
	}
	if tableNumber.Valid {
		order.TableNumber = tableNumber.String
	}
	return &order, nil
}

func GetOrderById(orderId string) *models.Order {
	if orderId == "" {
		return nil
	}
	query := `SELECT id, restaurant_id, table_id, session_id, ticket_number, status, subtotal_cents, tax_cents, total_cents, notes, status_updated_by, created_at, updated_at
		FROM orders WHERE id = ? LIMIT 1`
	order, err := scanOrder(db.Client().QueryRow(query, orderId), false)
	if err != nil {
		logger.Error("Order Repository :: Error while fetching order by id :: ", err)
		return nil
	}
	order.Items = ListOrderItemsByOrderId(order.Id)
	return order
}

func ListOrdersBySessionId(sessionId string) []models.Order {
	orders := []models.Order{}
	if sessionId == "" {
		return orders
	}
	query := `SELECT id, restaurant_id, table_id, session_id, ticket_number, status, subtotal_cents, tax_cents, total_cents, notes, status_updated_by, created_at, updated_at
		FROM orders WHERE session_id = ? ORDER BY created_at ASC`
	rows, err := db.Client().Query(query, sessionId)
	if err != nil {
		logger.Error("Order Repository :: Error while listing orders by session :: ", err)
		return orders
	}
	defer rows.Close()

	for rows.Next() {
		order, scanErr := scanOrder(rows, false)
		if scanErr != nil {
			logger.Error("Order Repository :: Error while scanning order :: ", scanErr)
			continue
		}
		order.Items = ListOrderItemsByOrderId(order.Id)
		orders = append(orders, *order)
	}
	return orders
}

func ListActiveOrdersByRestaurantId(restaurantId string) []models.Order {
	orders := []models.Order{}
	if restaurantId == "" {
		return orders
	}
	query := `SELECT o.id, o.restaurant_id, o.table_id, o.session_id, o.ticket_number, o.status, o.subtotal_cents, o.tax_cents, o.total_cents, o.notes, o.status_updated_by, o.created_at, o.updated_at, t.table_number
		FROM orders o
		INNER JOIN ` + "`tables`" + ` t ON t.id = o.table_id
		WHERE o.restaurant_id = ? AND o.status IN ('pending', 'preparing', 'ready')
		ORDER BY o.created_at ASC`
	rows, err := db.Client().Query(query, restaurantId)
	if err != nil {
		logger.Error("Order Repository :: Error while listing active orders :: ", err)
		return orders
	}
	defer rows.Close()

	for rows.Next() {
		order, scanErr := scanOrder(rows, true)
		if scanErr != nil {
			logger.Error("Order Repository :: Error while scanning active order :: ", scanErr)
			continue
		}
		order.Items = ListOrderItemsByOrderId(order.Id)
		orders = append(orders, *order)
	}
	return orders
}

func UpdateOrderStatus(orderId string, status string, updatedBy string) *models.Order {
	if orderId == "" || status == "" {
		return nil
	}
	var updatedByValue any
	if updatedBy == "" {
		updatedByValue = nil
	} else {
		updatedByValue = updatedBy
	}
	query := "UPDATE orders SET status = ?, status_updated_by = ?, updated_at = ? WHERE id = ?"
	result, err := db.Client().Exec(query, status, updatedByValue, time.Now().UTC(), orderId)
	if err != nil {
		logger.Error("Order Repository :: Error while updating order status :: ", err)
		return nil
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil || affectedRows == 0 {
		logger.Error("Order Repository :: No order updated for id :: ", orderId)
		return nil
	}
	return GetOrderById(orderId)
}
