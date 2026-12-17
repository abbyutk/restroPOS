package admin

import (
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"
)

func AddNewCategory(userId string, categoryPayload models.Category) response.Response {
	if userId == "" {
		return response.Response{
			Success:    false,
			Message:    "Unauthorized",
			StatusCode: "ERR_UNAUTHORIZED",
		}
	}
	if !repository.IsRestaurantMember(userId, categoryPayload.RestaurantId) {
		return response.Response{
			Success:    false,
			Message:    "You are not a member of this restaurant",
			StatusCode: "ERR_FORBIDDEN",
		}
	}

	restaurant := repository.GetRestaurantById(categoryPayload.RestaurantId)
	if restaurant == nil {
		return response.Response{
			Success:    false,
			Message:    "Restaurant not found",
			StatusCode: "ENOENT_RESTAURANT",
		}
	}
	if !canAddMenuItem(restaurant.OnboardingStep) {
		return onboardingBlockedResponse("Complete table setup before adding categories")
	}

	category := repository.AddCategory(categoryPayload)
	if category == nil {
		return response.Response{
			Success:    false,
			Message:    "Unable to add category at this moment, please try again...",
			StatusCode: "ERR_SQL",
			Data:       categoryPayload,
		}
	}

	advanceOnboardingAfterMenuAdd(categoryPayload.RestaurantId, restaurant.OnboardingStep)

	return response.Response{
		Success: true,
		Message: "Category added successfully",
		Data:    category,
	}
}

func ListRestaurantCategories(userId string, restaurantId string) response.Response {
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

	categories := repository.ListCategoriesByRestaurantId(restaurantId)
	return response.Response{
		Success: true,
		Message: "Categories fetched successfully",
		Data:    categories,
	}
}
