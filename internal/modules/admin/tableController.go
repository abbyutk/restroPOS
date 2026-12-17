package admin

import (
	"crypto/rand"
	"encoding/hex"
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/response"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func generateQrToken() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func addTable(context *gin.Context) {
	isActive := true
	isActiveRaw := context.PostForm("is_active")
	if isActiveRaw != "" {
		parsedActive, err := strconv.ParseBool(isActiveRaw)
		if err != nil {
			response.Error(context, 400, "Please enter a valid is_active value.", nil)
			return
		}
		isActive = parsedActive
	}

	qrToken, qrTokenErr := generateQrToken()
	if qrTokenErr != nil {
		response.Error(context, 500, "Unable to generate table QR token.", nil)
		return
	}

	userId := context.GetString("userId")
	tableInfo := models.Table{
		Id:           uuid.New().String(),
		RestaurantId: context.PostForm("restaurant_id"),
		TableNumber:  context.PostForm("table_number"),
		QrToken:      qrToken,
		IsActive:     isActive,
		CreatedBy:    userId,
		UpdatedBy:    userId,
	}

	validationErrorList := ValidateAddTableRequestPayload(tableInfo)
	if len(validationErrorList) > 0 {
		response.Error(context, 400, "Input Validation failed", map[string][]string{"errorList": validationErrorList})
		return
	}

	addTableResponse := AddNewTable(userId, tableInfo)
	if !addTableResponse.Success {
		statusCode := 400
		if addTableResponse.StatusCode == "ERR_FORBIDDEN" {
			statusCode = 403
		}
		if addTableResponse.StatusCode == "ERR_UNAUTHORIZED" {
			statusCode = 401
		}
		response.Error(context, statusCode, addTableResponse.Message, nil)
		return
	}
	response.Success(context, 200, "Table added successfully.", map[string]any{"table": addTableResponse.Data})
}

func updateTable(context *gin.Context) {
	isActiveRaw := context.PostForm("is_active")
	if isActiveRaw == "" {
		response.Error(context, 400, "is_active is required.", nil)
		return
	}
	isActive, err := strconv.ParseBool(isActiveRaw)
	if err != nil {
		response.Error(context, 400, "Please enter a valid is_active value.", nil)
		return
	}

	userId := context.GetString("userId")
	tableInfo := models.Table{
		Id:           context.PostForm("id"),
		RestaurantId: context.PostForm("restaurant_id"),
		TableNumber:  context.PostForm("table_number"),
		IsActive:     isActive,
		UpdatedBy:    userId,
	}

	validationErrorList := ValidateUpdateTableRequestPayload(tableInfo)
	if len(validationErrorList) > 0 {
		response.Error(context, 400, "Input Validation failed", map[string][]string{"errorList": validationErrorList})
		return
	}

	updateTableResponse := UpdateExistingTable(userId, tableInfo)
	if !updateTableResponse.Success {
		statusCode := 400
		if updateTableResponse.StatusCode == "ERR_FORBIDDEN" {
			statusCode = 403
		}
		if updateTableResponse.StatusCode == "ERR_UNAUTHORIZED" {
			statusCode = 401
		}
		response.Error(context, statusCode, updateTableResponse.Message, nil)
		return
	}
	response.Success(context, 200, "Table updated successfully.", map[string]any{"table": updateTableResponse.Data})
}

func listTables(context *gin.Context) {
	restaurantId := context.Query("restaurant_id")
	listResponse := ListRestaurantTables(context.GetString("userId"), restaurantId)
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
	response.Success(context, 200, listResponse.Message, map[string]any{"tableList": listResponse.Data})
}
