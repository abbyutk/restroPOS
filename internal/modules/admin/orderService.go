package admin

import (
	"restro-pos/internal/core/config"
	"restro-pos/internal/core/events"
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"
)

func ListActiveRestaurantOrders(userId string, restaurantId string) response.Response {
	if userId == "" {
		return response.Response{Success: false, Message: "Unauthorized", StatusCode: "ERR_UNAUTHORIZED"}
	}
	if restaurantId == "" {
		return response.Response{Success: false, Message: "restaurant_id is required", StatusCode: "ERR_VALIDATION"}
	}
	if !repository.IsRestaurantMember(userId, restaurantId) {
		return response.Response{Success: false, Message: "You are not a member of this restaurant", StatusCode: "ERR_FORBIDDEN"}
	}

	orders := repository.ListActiveOrdersByRestaurantId(restaurantId)
	return response.Response{
		Success: true,
		Message: "Active orders fetched successfully",
		Data:    orders,
	}
}

func UpdateRestaurantOrderStatus(userId string, orderId string, status string, sessionId string) response.Response {
	if userId == "" {
		return response.Response{Success: false, Message: "Unauthorized", StatusCode: "ERR_UNAUTHORIZED"}
	}
	if orderId == "" {
		return response.Response{Success: false, Message: "order_id is required", StatusCode: "ERR_VALIDATION"}
	}
	allowedStatuses := map[string]bool{
		"pending":   true,
		"preparing": true,
		"ready":     true,
		"served":    true,
		"cancelled": true,
	}
	if !allowedStatuses[status] {
		return response.Response{Success: false, Message: "Invalid order status", StatusCode: "ERR_VALIDATION"}
	}

	order := repository.GetOrderById(orderId)
	if order == nil {
		return response.Response{Success: false, Message: "Order not found", StatusCode: "ENOENT_ORDER"}
	}
	if !repository.IsRestaurantMember(userId, order.RestaurantId) {
		return response.Response{Success: false, Message: "You are not a member of this restaurant", StatusCode: "ERR_FORBIDDEN"}
	}

	updatedOrder := repository.UpdateOrderStatus(orderId, status, userId)
	if updatedOrder == nil {
		return response.Response{Success: false, Message: "Unable to update order status", StatusCode: "ERR_SQL"}
	}

	events.HubInstance.Publish(sessionId, config.Session, events.Event{
		Type:    models.OrderCreated,
		Message: "Order updated.",
		Payload: map[string]any{
			"order_id":   orderId,
			"session_id": sessionId,
			"status":     updatedOrder.Status,
		},
	})

	return response.Response{
		Success: true,
		Message: "Order status updated successfully",
		Data:    updatedOrder,
	}
}
