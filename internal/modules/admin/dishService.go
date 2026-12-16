package admin

import (
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"
)

func AddNewDish(userId string, dishPayload models.Dish) response.Response {
	if userId == "" {
		return response.Response{
			Success:    false,
			Message:    "Unauthorized",
			StatusCode: "ERR_UNAUTHORIZED",
		}
	}
	if !repository.IsRestaurantMember(userId, dishPayload.RestaurantId) {
		return response.Response{
			Success:    false,
			Message:    "You are not a member of this restaurant",
			StatusCode: "ERR_FORBIDDEN",
		}
	}

	dish := repository.AddDish(dishPayload)
	if dish == nil {
		return response.Response{
			Success:    false,
			Message:    "Unable to add dish at this moment, please try again...",
			StatusCode: "ERR_SQL",
			Data:       dishPayload,
		}
	}
	return response.Response{
		Success: true,
		Message: "Dish added successfully",
		Data:    dish,
	}
}

func ListRestaurantDishes(userId string, restaurantId string, categoryId string) response.Response {
	if userId == "" {
		return response.Response{
			Success:    false,
			Message:    "Unauthorized",
			StatusCode: "ERR_UNAUTHORIZED",
		}
	}
	if restaurantId == "" {
		return response.Response{
			Success:    false,
			Message:    "restaurant_id is required",
			StatusCode: "ERR_VALIDATION",
		}
	}
	if !repository.IsRestaurantMember(userId, restaurantId) {
		return response.Response{
			Success:    false,
			Message:    "You are not a member of this restaurant",
			StatusCode: "ERR_FORBIDDEN",
		}
	}

	dishes := repository.ListDishesByRestaurantId(restaurantId, categoryId)
	return response.Response{
		Success: true,
		Message: "Dishes fetched successfully",
		Data:    dishes,
	}
}
