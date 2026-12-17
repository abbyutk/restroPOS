package admin

import (
	"os"
	"path/filepath"
	"restro-pos/internal/core/config"
	"restro-pos/internal/core/logger"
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

	dishImageFile, dishImageFileError := context.FormFile("dish_image")

	if dishImageFileError != nil {
		response.Error(context, 400, "Please upload a valid image file. Max:1MB file.", nil)
		return
	}

	dishInfo := models.Dish{
		Id:           uuid.New().String(),
		RestaurantId: context.PostForm("restaurant_id"),
		CategoryId:   context.PostForm("category_id"),
		Name:         context.PostForm("name"),
		Description:  context.PostForm("description"),
		Price:        parsedPrice,
		Image:        dishImageFile,
		DietaryTags:  dietaryTags,
		IsAvailable:  isAvailable,
		CreatedBy:    context.GetString("userId"),
	}

	validationErrorList := ValidateAddDishRequestPayload(dishInfo)
	if len(validationErrorList) > 0 {
		response.Error(context, 400, "Input Validation failed", map[string][]string{"errorList": validationErrorList})
		return
	}
	dishImageExtension := filepath.Ext(dishInfo.Image.Filename)
	dishImageNewFileName := (uuid.New().String()) + dishImageExtension
	dishImageFilePath := filepath.Join(config.UploadImagePath, dishImageNewFileName)
	dishInfo.ImageURL = dishImageFilePath
	context.SaveUploadedFile(dishImageFile, dishImageFilePath)

	addDishResponse := AddNewDish(context.GetString("userId"), dishInfo)
	if !addDishResponse.Success {
		err := os.Remove(dishInfo.ImageURL)
		if err != nil {
			logger.Error("Error deleting file.")
		}
		statusCode := 400
		if addDishResponse.StatusCode == "ERR_FORBIDDEN" {
			statusCode = 403
		}
		if addDishResponse.StatusCode == "ERR_UNAUTHORIZED" {
			statusCode = 401
		}
		response.Error(context, statusCode, addDishResponse.Message, nil)
		return
	}
	response.Success(context, 200, "Dish added successfully.", map[string]any{"dish": addDishResponse.Data})
}

func updateDish(context *gin.Context) {
	parsedPrice, parsedPriceErr := strconv.ParseFloat(context.PostForm("price"), 64)
	if parsedPriceErr != nil {
		response.Error(context, 400, "Please enter a valid price.", nil)
		return
	}

	isAvailableRaw := context.PostForm("is_available")
	if isAvailableRaw == "" {
		response.Error(context, 400, "is_available is required.", nil)
		return
	}
	isAvailable, err := strconv.ParseBool(isAvailableRaw)
	if err != nil {
		response.Error(context, 400, "Please enter a valid is_available value.", nil)
		return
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
		Id:           context.PostForm("id"),
		RestaurantId: context.PostForm("restaurant_id"),
		CategoryId:   context.PostForm("category_id"),
		Name:         context.PostForm("name"),
		Description:  context.PostForm("description"),
		Price:        parsedPrice,
		DietaryTags:  dietaryTags,
		IsAvailable:  isAvailable,
	}

	dishImageFile, dishImageFileError := context.FormFile("dish_image")
	if dishImageFileError == nil {
		dishInfo.Image = dishImageFile
	}

	validationErrorList := ValidateUpdateDishRequestPayload(dishInfo)
	if len(validationErrorList) > 0 {
		response.Error(context, 400, "Input Validation failed", map[string][]string{"errorList": validationErrorList})
		return
	}

	if dishInfo.Image != nil {
		dishImageExtension := filepath.Ext(dishInfo.Image.Filename)
		dishImageNewFileName := uuid.New().String() + dishImageExtension
		if saveErr := context.SaveUploadedFile(dishInfo.Image, config.UploadImagePath+dishImageNewFileName); saveErr != nil {
			response.Error(context, 500, "Unable to save dish image.", nil)
			return
		}
		dishInfo.ImageURL = filepath.Join(config.UploadImagePath, dishImageNewFileName)
	}

	updateDishResponse := UpdateExistingDish(context.GetString("userId"), dishInfo)
	if !updateDishResponse.Success {
		if dishInfo.Image != nil {
			err := os.Remove(dishInfo.ImageURL)
			if err != nil {
				logger.Error("Error deleting file.")
			}
		}
		statusCode := 400
		if updateDishResponse.StatusCode == "ERR_FORBIDDEN" {
			statusCode = 403
		}
		if updateDishResponse.StatusCode == "ERR_UNAUTHORIZED" {
			statusCode = 401
		}
		response.Error(context, statusCode, updateDishResponse.Message, nil)
		return
	}
	response.Success(context, 200, "Dish updated successfully.", map[string]any{"dish": updateDishResponse.Data})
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
		response.Error(context, statusCode, listResponse.Message, nil)
		return
	}
	response.Success(context, 200, listResponse.Message, map[string]any{"dishList": listResponse.Data})
}
