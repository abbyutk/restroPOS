package admin

import (
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/response"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func addDish(context *gin.Context) {
	parsedPrice, parsedPriceErr := strconv.ParseFloat(context.PostForm("price"), 64)
	if parsedPriceErr != nil {
		response.Error(context, 400, "Please enter a valid price.", nil)
		return
	}

	isAvailable := true
	isAvailableRaw := context.PostForm("is_available")
	if isAvailableRaw != "" {
		parsedAvailable, err := strconv.ParseBool(isAvailableRaw)
		if err != nil {
			response.Error(context, 400, "Please enter a valid is_available value.", nil)
			return
		}
		isAvailable = parsedAvailable
	}

	dietaryTags := []string{}
	dietaryTagsRaw := strings.TrimSpace(context.PostForm("dietary_tags"))
	if dietaryTagsRaw != "" {
		for _, tag := range strings.Split(dietaryTagsRaw, ",") {
			trimmedTag := strings.TrimSpace(tag)
			if trimmedTag != "" {
				dietaryTags = append(dietaryTags, trimmedTag)
			}
		}
	}

	dishInfo := models.Dish{
		Id:           uuid.New().String(),
		RestaurantId: context.PostForm("restaurant_id"),
		CategoryId:   context.PostForm("category_id"),
		Name:         context.PostForm("name"),
		Description:  context.PostForm("description"),
		Price:        parsedPrice,
		ImageURL:     context.PostForm("image_url"),
		DietaryTags:  dietaryTags,
		IsAvailable:  isAvailable,
		CreatedBy:    context.GetString("userId"),
	}

	validationErrorList := ValidateAddDishRequestPayload(dishInfo)
	if len(validationErrorList) > 0 {
		response.Error(context, 400, "Input Validation failed", map[string][]string{"errorList": validationErrorList})
		return
	}

	addDishResponse := AddNewDish(context.GetString("userId"), dishInfo)
	if !addDishResponse.Success {
		statusCode := 400
		if addDishResponse.StatusCode == "ERR_FORBIDDEN" {
			statusCode = 403
		}
		if addDishResponse.StatusCode == "ERR_UNAUTHORIZED" {
			statusCode = 401
		}
		response.Error(context, statusCode, addDishResponse.Message, addDishResponse.Data)
		return
	}
	response.Success(context, 200, "Dish added successfully.", addDishResponse.Data)
}

func listDishes(context *gin.Context) {
	restaurantId := context.Query("restaurant_id")
	categoryId := context.Query("category_id")
	listResponse := ListRestaurantDishes(context.GetString("userId"), restaurantId, categoryId)
	if !listResponse.Success {
		statusCode := 400
		if listResponse.StatusCode == "ERR_FORBIDDEN" {
			statusCode = 403
		}
		if listResponse.StatusCode == "ERR_UNAUTHORIZED" {
			statusCode = 401
		}
		response.Error(context, statusCode, listResponse.Message, listResponse.Data)
		return
	}
	response.Success(context, 200, listResponse.Message, listResponse.Data)
}
