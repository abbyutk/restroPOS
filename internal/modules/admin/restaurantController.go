package admin

import (
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/response"
	"strconv"
	"uuid"

	"github.com/gin-gonic/gin"
)

func addRestaurant(context *gin.Context) {

	countryTaxRate, err := strconv.ParseFloat(context.PostForm("sales_tax_percentage"), 64)

	if err != nil {
		response.Error(context, 400, "Please select a valid tax rate.", nil)
		return
	}

	restaurantID := uuid.NewV4().String()

	//Restro general info
	restaurantInfo := models.Restaurant{
		Id:               restaurantID,
		Name:             context.PostForm("name"),
		City:             context.PostForm("city"),
		StreetAddress1:   context.PostForm("street_address_1"),
		StreetAddress2:   context.PostForm("street_address_2"),
		Landmark:         context.PostForm("landmark"),
		Province:         context.PostForm("province"),
		ZipCode:          context.PostForm("zip_code"),
		CountryCode:      context.PostForm("country_code"),
		Phone:            context.PostForm("phone"),
		PhoneCountryCode: context.PostForm("phone_country_code"),
		TaxRateBps:       int(countryTaxRate * 100),
		CreatedBy:        context.GetString("userId"),
		Slug:             restaurantID,
		OnboardingStep:   "profile",
	}

	validationErrorList := ValidateAddRestaurantRequestPayload(restaurantInfo)

	if len(validationErrorList) > 0 {
		response.Error(context, 400, "Input Validation failed", map[string][]string{"errorList": validationErrorList})
		return
	}

	addRestaurantResponse := AddNewRestaurant(restaurantInfo)

	if addRestaurantResponse.Success == false {
		response.Error(context, 400, addRestaurantResponse.Message, nil)
		return
	}
	response.Success(context, 200, "Restaurant added successfully.", map[string]any{"restaurant": addRestaurantResponse.Data})
}

func listRestaurants(context *gin.Context) {
	listResponse := ListMemberRestaurants(context.GetString("userId"))
	if !listResponse.Success {
		statusCode := 400
		if listResponse.StatusCode == "ERR_UNAUTHORIZED" {
			statusCode = 401
		}
		response.Error(context, statusCode, listResponse.Message, nil)
		return
	}
	response.Success(context, 200, listResponse.Message, map[string]any{"restaurantList": listResponse.Data})
}
