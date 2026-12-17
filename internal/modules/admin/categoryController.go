package admin

import (
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/response"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func addCategory(context *gin.Context) {
	sortOrder := 0
	sortOrderRaw := context.PostForm("sort_order")
	if sortOrderRaw != "" {
		parsedSortOrder, err := strconv.Atoi(sortOrderRaw)
		if err != nil {
			response.Error(context, 400, "Please enter a valid sort_order.", nil)
			return
		}
		sortOrder = parsedSortOrder
	}

	categoryInfo := models.Category{
		Id:           uuid.New().String(),
		RestaurantId: context.PostForm("restaurant_id"),
		Name:         context.PostForm("name"),
		SortOrder:    sortOrder,
	}

	validationErrorList := ValidateAddCategoryRequestPayload(categoryInfo)
	if len(validationErrorList) > 0 {
		response.Error(context, 400, "Input Validation failed", map[string][]string{"errorList": validationErrorList})
		return
	}

	addCategoryResponse := AddNewCategory(context.GetString("userId"), categoryInfo)
	if !addCategoryResponse.Success {
		statusCode := 400
		if addCategoryResponse.StatusCode == "ERR_FORBIDDEN" {
			statusCode = 403
		}
		if addCategoryResponse.StatusCode == "ERR_UNAUTHORIZED" {
			statusCode = 401
		}
		response.Error(context, statusCode, addCategoryResponse.Message, nil)
		return
	}
	response.Success(context, 200, "Category added successfully.", map[string]any{"category": addCategoryResponse.Data})
}

func listCategories(context *gin.Context) {
	restaurantId := context.Query("restaurant_id")
	listResponse := ListRestaurantCategories(context.GetString("userId"), restaurantId)
	if !listResponse.Success {
		statusCode := 400
		if listResponse.StatusCode == "ERR_FORBIDDEN" {
			statusCode = 403
		}
		if listResponse.StatusCode == "ERR_UNAUTHORIZED" {
			statusCode = 401
		}
		response.Error(context, statusCode, listResponse.Message, nil)
		return
	}
	response.Success(context, 200, listResponse.Message, map[string]any{"categoryList": listResponse.Data})
}
