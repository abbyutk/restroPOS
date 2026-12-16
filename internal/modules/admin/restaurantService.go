package admin

import (
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"
)

func AddNewRestaurant(restaurantPayload models.Restaurant) response.Response {
	//Step 1 :: Fetch currency for the restaurant
	countryInformation := repository.GetCountryByCode(restaurantPayload.CountryCode)

	if countryInformation == nil {
		return response.Response{
			Success:    false,
			Message:    "Please select a valid country.",
			StatusCode: "ENOENT_COUNTRY",
		}
	}
	restaurantPayload.Currency = countryInformation.CurrencyCode
	restaurant := repository.AddNewRestaurant(restaurantPayload)
	if restaurant == nil {
		return response.Response{
			Success:    false,
			Message:    "Unable to add Restaurant at this moment, please try again...",
			StatusCode: "ERR_SQL",
			Data:       restaurantPayload,
		}
	}

	isMemberAdded := repository.AddRestaurantMember(restaurant.Id, restaurant.CreatedBy, "admin")
	if !isMemberAdded {
		return response.Response{
			Success:    false,
			Message:    "Restaurant created but failed to assign admin membership.",
			StatusCode: "ERR_MEMBER_SQL",
			Data:       restaurant,
		}
	}

	return response.Response{
		Success: true,
		Message: "Restaurant added successfully",
		Data:    restaurant,
	}
}

func ListMemberRestaurants(userId string) response.Response {
	if userId == "" {
		return response.Response{
			Success:    false,
			Message:    "Unauthorized",
			StatusCode: "ERR_UNAUTHORIZED",
		}
	}
	restaurants := repository.ListRestaurantsForMember(userId)
	return response.Response{
		Success: true,
		Message: "Restaurants fetched successfully",
		Data:    restaurants,
	}
}
