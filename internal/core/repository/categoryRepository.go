package repository

import (
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
)

func AddCategory(categoryPayload models.Category) *models.Category {
	query := "INSERT INTO categories (id, restaurant_id, name, sort_order) VALUES (?, ?, ?, ?)"
	result, err := db.Client().Exec(query,
		categoryPayload.Id,
		categoryPayload.RestaurantId,
		categoryPayload.Name,
		categoryPayload.SortOrder,
	)
	if err != nil {
		logger.Error("Category Repository :: Error while adding category :: ", err)
		return nil
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil || affectedRows == 0 {
		logger.Error("Category Repository :: Error while adding category affectedRows :: ", affectedRowsError)
		return nil
	}
	return &categoryPayload
}

func ListCategoriesByRestaurantId(restaurantId string) []models.Category {
	categories := []models.Category{}
	if restaurantId == "" {
		return categories
	}
	query := "SELECT id, restaurant_id, name, sort_order FROM categories WHERE restaurant_id = ? ORDER BY sort_order ASC, name ASC"
	rows, err := db.Client().Query(query, restaurantId)
	if err != nil {
		logger.Error("Category Repository :: Error while listing categories :: ", err)
		return categories
	}
	defer rows.Close()

	for rows.Next() {
		var category models.Category
		scanErr := rows.Scan(&category.Id, &category.RestaurantId, &category.Name, &category.SortOrder)
		if scanErr != nil {
			logger.Error("Category Repository :: Error while scanning category :: ", scanErr)
			continue
		}
		categories = append(categories, category)
	}
	return categories
}
