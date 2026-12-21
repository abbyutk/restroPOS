package admin

import (
	"restro-pos/internal/core/config"
	"restro-pos/internal/core/events"
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"
)

func ListRestaurantSessions(userId string, restaurantId string, status string) response.Response {
	if userId == "" {
		return response.Response{Success: false, Message: "Unauthorized", StatusCode: "ERR_UNAUTHORIZED"}
	}
	if restaurantId == "" {
		return response.Response{Success: false, Message: "restaurant_id is required", StatusCode: "ERR_VALIDATION"}
	}
	if !repository.IsRestaurantMember(userId, restaurantId) {
		return response.Response{Success: false, Message: "You are not a member of this restaurant", StatusCode: "ERR_FORBIDDEN"}
	}
	if status != "" && status != "open" && status != "closed" {
		return response.Response{Success: false, Message: "status must be open or closed", StatusCode: "ERR_VALIDATION"}
	}

	sessions := repository.ListSessionsByRestaurantId(restaurantId, status)
	return response.Response{
		Success: true,
		Message: "Sessions fetched successfully",
		Data:    sessions,
	}
}

func GetRestaurantSessionDetail(userId string, sessionId string) response.Response {
	if userId == "" {
		return response.Response{Success: false, Message: "Unauthorized", StatusCode: "ERR_UNAUTHORIZED"}
	}
	if sessionId == "" {
		return response.Response{Success: false, Message: "session_id is required", StatusCode: "ERR_VALIDATION"}
	}

	session := repository.GetSessionById(sessionId)
	if session == nil {
		return response.Response{Success: false, Message: "Session not found", StatusCode: "ENOENT_SESSION"}
	}
	if !repository.IsRestaurantMember(userId, session.RestaurantId) {
		return response.Response{Success: false, Message: "You are not a member of this restaurant", StatusCode: "ERR_FORBIDDEN"}
	}

	orders := repository.ListOrdersBySessionId(sessionId)
	return response.Response{
		Success: true,
		Message: "Session detail fetched successfully",
		Data: map[string]any{
			"session":   session,
			"orderList": orders,
		},
	}
}

func CloseRestaurantSession(userId string, sessionId string) response.Response {
	if userId == "" {
		return response.Response{Success: false, Message: "Unauthorized", StatusCode: "ERR_UNAUTHORIZED"}
	}
	if sessionId == "" {
		return response.Response{Success: false, Message: "session_id is required", StatusCode: "ERR_VALIDATION"}
	}

	session := repository.GetSessionById(sessionId)
	if session == nil {
		return response.Response{Success: false, Message: "Session not found", StatusCode: "ENOENT_SESSION"}
	}
	if !repository.IsRestaurantMember(userId, session.RestaurantId) {
		return response.Response{Success: false, Message: "You are not a member of this restaurant", StatusCode: "ERR_FORBIDDEN"}
	}
	if session.Status == "closed" {
		return response.Response{Success: false, Message: "Session is already closed", StatusCode: "ERR_SESSION_CLOSED"}
	}

	closedSession := repository.CloseSession(sessionId, session.PaymentStatus, "admin", userId)
	if closedSession == nil {
		return response.Response{Success: false, Message: "Unable to close session", StatusCode: "ERR_SQL"}
	}
	events.HubInstance.Publish(sessionId, config.Session, events.Event{
		Type:    config.Session,
		Message: "Session ended successfully.",
		Payload: map[string]any{
			"session_id":    sessionId,
			"restaurant_id": session.RestaurantId,
			"closed_by":     "Restaurant",
		},
	})
	return response.Response{
		Success: true,
		Message: "Session closed successfully",
		Data:    closedSession,
	}
}
