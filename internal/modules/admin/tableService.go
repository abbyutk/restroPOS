package admin

import (
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"
)

func AddNewTable(userId string, tablePayload models.Table) response.Response {
	if userId == "" {
		return response.Response{
			Success:    false,
			Message:    "Unauthorized",
			StatusCode: "ERR_UNAUTHORIZED",
		}
	}
	if !repository.IsRestaurantMember(userId, tablePayload.RestaurantId) {
		return response.Response{
			Success:    false,
			Message:    "You are not a member of this restaurant",
			StatusCode: "ERR_FORBIDDEN",
		}
	}

	restaurant := repository.GetRestaurantById(tablePayload.RestaurantId)
	if restaurant == nil {
		return response.Response{
			Success:    false,
			Message:    "Restaurant not found",
			StatusCode: "ENOENT_RESTAURANT",
		}
	}

	table := repository.AddTable(tablePayload)
	if table == nil {
		return response.Response{
			Success:    false,
			Message:    "Unable to add table at this moment, please try again...",
			StatusCode: "ERR_SQL",
			Data:       tablePayload,
		}
	}

	advanceOnboardingAfterTableAdd(tablePayload.RestaurantId, restaurant.OnboardingStep)

	return response.Response{
		Success: true,
		Message: "Table added successfully",
		Data:    table,
	}
}

func UpdateExistingTable(userId string, tablePayload models.Table) response.Response {
	if userId == "" {
		return response.Response{
			Success:    false,
			Message:    "Unauthorized",
			StatusCode: "ERR_UNAUTHORIZED",
		}
	}

	existingTable := repository.GetTableById(tablePayload.Id)
	if existingTable == nil {
		return response.Response{
			Success:    false,
			Message:    "Table not found",
			StatusCode: "ENOENT_TABLE",
		}
	}
	if existingTable.RestaurantId != tablePayload.RestaurantId {
		return response.Response{
			Success:    false,
			Message:    "Table does not belong to this restaurant",
			StatusCode: "ERR_VALIDATION",
		}
	}
	if !repository.IsRestaurantMember(userId, existingTable.RestaurantId) {
		return response.Response{
			Success:    false,
			Message:    "You are not a member of this restaurant",
			StatusCode: "ERR_FORBIDDEN",
		}
	}

	tablePayload.QrToken = existingTable.QrToken
	updatedTable := repository.UpdateTable(tablePayload)
	if updatedTable == nil {
		return response.Response{
			Success:    false,
			Message:    "Unable to update table at this moment, please try again...",
			StatusCode: "ERR_SQL",
			Data:       tablePayload,
		}
	}
	updatedTable.QrToken = existingTable.QrToken
	updatedTable.CreatedBy = existingTable.CreatedBy
	updatedTable.CreatedAt = existingTable.CreatedAt

	return response.Response{
		Success: true,
		Message: "Table updated successfully",
		Data:    updatedTable,
	}
}

func ListRestaurantTables(userId string, restaurantId string) response.Response {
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

	tables := repository.ListTablesByRestaurantId(restaurantId)
	return response.Response{
		Success: true,
		Message: "Tables fetched successfully",
		Data:    tables,
	}
}
