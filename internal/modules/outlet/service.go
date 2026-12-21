package outlet

import (
	"encoding/json"
	"math"
	"restro-pos/internal/core/config"
	"restro-pos/internal/core/events"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"

	"github.com/google/uuid"
)

type orderItemRequest struct {
	DishId   string `json:"dish_id"`
	Quantity int    `json:"quantity"`
}

func StartSession(qrToken string, customerId string) response.Response {
	if qrToken == "" {
		return response.Response{
			Success:    false,
			Message:    "qr_token is required",
			StatusCode: "ERR_VALIDATION",
		}
	}

	table := repository.GetTableByQrToken(qrToken)
	if table == nil {
		return response.Response{
			Success:    false,
			Message:    "Invalid QR code",
			StatusCode: "ENOENT_TABLE",
		}
	}
	if !table.IsActive {
		return response.Response{
			Success:    false,
			Message:    "This table is not active",
			StatusCode: "ERR_TABLE_INACTIVE",
		}
	}

	existingSession := repository.GetOpenSessionByTableId(table.Id)
	if existingSession != nil {
		return response.Response{
			Success: true,
			Message: "Session already open for this table",
			Data:    existingSession,
		}
	}
	sessionObject := models.Session{
		Id:           uuid.New().String(),
		RestaurantId: table.RestaurantId,
		TableId:      table.Id,
	}
	if customerId != "" {
		sessionObject.CreatedBy = customerId
	}
	session := repository.CreateSession(sessionObject)
	if session == nil {
		return response.Response{
			Success:    false,
			Message:    "Unable to start session",
			StatusCode: "ERR_SQL",
		}
	}
	events.HubInstance.Publish(session.Id, config.Restaurant, events.Event{
		Type:    models.SessionStarted,
		Message: "Session started.",
		Payload: map[string]any{
			"session_id":    session.Id,
			"restaurant_id": session.RestaurantId,
			"table_id":      session.TableId,
			"table_number":  table.TableNumber,
			"status":        session.Status,
		},
	})
	return response.Response{
		Success: true,
		Message: "Session started successfully",
		Data:    session,
	}
}

func GetSessionDetails(sessionId string) response.Response {
	if sessionId == "" {
		return response.Response{
			Success:    false,
			Message:    "session_id is required",
			StatusCode: "ERR_VALIDATION",
		}
	}
	session := repository.GetSessionById(sessionId)
	if session == nil {
		return response.Response{
			Success:    false,
			Message:    "Session not found",
			StatusCode: "ENOENT_SESSION",
		}
	}
	orders := repository.ListOrdersBySessionId(sessionId)
	return response.Response{
		Success: true,
		Message: "Session fetched successfully",
		Data: map[string]any{
			"session":   session,
			"orderList": orders,
		},
	}
}

func GetMenuByQrToken(qrToken string) response.Response {
	if qrToken == "" {
		return response.Response{
			Success:    false,
			Message:    "qr_token is required",
			StatusCode: "ERR_VALIDATION",
		}
	}
	table := repository.GetTableByQrToken(qrToken)
	if table == nil {
		return response.Response{
			Success:    false,
			Message:    "Invalid QR code",
			StatusCode: "ENOENT_TABLE",
		}
	}
	dishes := repository.ListAvailableDishesByRestaurantId(table.RestaurantId)
	return response.Response{
		Success: true,
		Message: "Menu fetched successfully",
		Data:    dishes,
	}
}

func AddOrder(sessionId string, itemsJSON string, notes string, customerId string) response.Response {
	if sessionId == "" {
		return response.Response{
			Success:    false,
			Message:    "session_id is required",
			StatusCode: "ERR_VALIDATION",
		}
	}
	if itemsJSON == "" {
		return response.Response{
			Success:    false,
			Message:    "items are required",
			StatusCode: "ERR_VALIDATION",
		}
	}

	var itemRequests []orderItemRequest
	if err := json.Unmarshal([]byte(itemsJSON), &itemRequests); err != nil || len(itemRequests) == 0 {
		return response.Response{
			Success:    false,
			Message:    "items must be a valid JSON array of dish_id and quantity",
			StatusCode: "ERR_VALIDATION",
		}
	}

	session := repository.GetSessionById(sessionId)
	if session == nil {
		return response.Response{
			Success:    false,
			Message:    "Session not found",
			StatusCode: "ENOENT_SESSION",
		}
	}
	if session.Status != "open" {
		return response.Response{
			Success:    false,
			Message:    "Cannot add order to a closed session",
			StatusCode: "ERR_SESSION_CLOSED",
		}
	}

	restaurant := repository.GetRestaurantById(session.RestaurantId)
	if restaurant == nil {
		return response.Response{
			Success:    false,
			Message:    "Restaurant not found",
			StatusCode: "ENOENT_RESTAURANT",
		}
	}

	orderItems := []models.OrderItem{}
	subtotalCents := 0
	for _, itemRequest := range itemRequests {
		if itemRequest.DishId == "" || itemRequest.Quantity <= 0 {
			return response.Response{
				Success:    false,
				Message:    "Each item needs dish_id and quantity > 0",
				StatusCode: "ERR_VALIDATION",
			}
		}
		dish := repository.GetDishById(itemRequest.DishId)
		if dish == nil || dish.RestaurantId != session.RestaurantId || !dish.IsAvailable {
			return response.Response{
				Success:    false,
				Message:    "One or more dishes are invalid or unavailable",
				StatusCode: "ERR_DISH",
			}
		}
		unitPriceCents := int(math.Round(dish.Price * 100))
		subtotalCents += unitPriceCents * itemRequest.Quantity
		orderItems = append(orderItems, models.OrderItem{
			DishId:           dish.Id,
			DishNameSnapshot: dish.Name,
			UnitPriceCents:   unitPriceCents,
			Quantity:         itemRequest.Quantity,
		})
	}

	taxCents := (subtotalCents * restaurant.TaxRateBps) / 10000
	totalCents := subtotalCents + taxCents
	orderObject := models.Order{
		Id:            uuid.New().String(),
		RestaurantId:  session.RestaurantId,
		TableId:       session.TableId,
		SessionId:     session.Id,
		TicketNumber:  repository.GetNextTicketNumber(session.RestaurantId),
		SubtotalCents: subtotalCents,
		TaxCents:      taxCents,
		TotalCents:    totalCents,
		Notes:         notes,
	}
	if customerId != "" {
		orderObject.CreatedBy = customerId
	}
	order := repository.CreateOrderWithItems(orderObject, orderItems)
	if order == nil {
		return response.Response{
			Success:    false,
			Message:    "Unable to place order",
			StatusCode: "ERR_SQL",
		}
	}
	events.HubInstance.Publish(session.Id, config.Restaurant, events.Event{
		Type:    models.OrderCreated,
		Message: "Order Received.",
		Payload: map[string]any{
			"order_id":      order.Id,
			"session_id":    session.Id,
			"restaurant_id": restaurant.Id,
			"table_number":  order.TableNumber,
			"status":        order.Status,
			"items":         order.Items,
		},
	})
	return response.Response{
		Success: true,
		Message: "Order placed successfully",
		Data:    order,
	}
}

func PaySession(sessionId string) response.Response {
	if sessionId == "" {
		return response.Response{
			Success:    false,
			Message:    "session_id is required",
			StatusCode: "ERR_VALIDATION",
		}
	}
	session := repository.GetSessionById(sessionId)
	if session == nil {
		return response.Response{
			Success:    false,
			Message:    "Session not found",
			StatusCode: "ENOENT_SESSION",
		}
	}
	if session.Status == "closed" {
		return response.Response{
			Success:    false,
			Message:    "Session is already closed",
			StatusCode: "ERR_SESSION_CLOSED",
		}
	}

	closedSession := repository.CloseSession(sessionId, "paid", "payment", "")
	if closedSession == nil {
		return response.Response{
			Success:    false,
			Message:    "Unable to mark payment and close session",
			StatusCode: "ERR_SQL",
		}
	}
	events.HubInstance.Publish(closedSession.RestaurantId, config.Restaurant, events.Event{
		Type:    models.SessionEnded,
		Message: "Session paid and ended successfully.",
		Payload: map[string]any{
			"session_id":    sessionId,
			"restaurant_id": session.RestaurantId,
			"closed_by":     "user",
		},
	})
	return response.Response{
		Success: true,
		Message: "Payment marked done and session closed",
		Data:    closedSession,
	}
}

func ListNearbyRestaurant(lat string, lng string) []models.Restaurant {
	return repository.ListNearbyRestaurant(lat, lng)
}

func getOutletDetails(outletId string) *models.Restaurant {
	outletDetails := repository.GetRestaurantById(outletId)
	logger.Info("Outlet service, fetch correct outlet details :: ", *outletDetails)
	return outletDetails
}
