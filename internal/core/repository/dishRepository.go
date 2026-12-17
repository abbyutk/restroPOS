package repository

import (
	"database/sql"
	"encoding/json"
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
)

func AddDish(dishPayload models.Dish) *models.Dish {
	dietaryTagsJSON, err := json.Marshal(dishPayload.DietaryTags)
	if err != nil {
		logger.Error("Dish Repository :: Error while marshaling dietary tags :: ", err)
		return nil
	}
	if dishPayload.DietaryTags == nil {
		dietaryTagsJSON = []byte("[]")
	}

	var categoryId any
	if dishPayload.CategoryId == "" {
		categoryId = nil
	} else {
		categoryId = dishPayload.CategoryId
	}

	var createdBy any
	if dishPayload.CreatedBy == "" {
		createdBy = nil
	} else {
		createdBy = dishPayload.CreatedBy
	}

	query := "INSERT INTO dishes (id, restaurant_id, category_id, name, description, price, image_url, dietary_tags, is_available, created_by) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)"
	result, execErr := db.Client().Exec(query,
		dishPayload.Id,
		dishPayload.RestaurantId,
		categoryId,
		dishPayload.Name,
		dishPayload.Description,
		dishPayload.Price,
		dishPayload.ImageURL,
		dietaryTagsJSON,
		dishPayload.IsAvailable,
		createdBy,
	)
	if execErr != nil {
		logger.Error("Dish Repository :: Error while adding dish :: ", execErr)
		return nil
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil || affectedRows == 0 {
		logger.Error("Dish Repository :: Error while adding dish affectedRows :: ", affectedRowsError)
		return nil
	}
	return &dishPayload
}

func UpdateDish(dishPayload models.Dish) *models.Dish {
	dietaryTagsJSON, err := json.Marshal(dishPayload.DietaryTags)
	if err != nil {
		logger.Error("Dish Repository :: Error while marshaling dietary tags :: ", err)
		return nil
	}
	if dishPayload.DietaryTags == nil {
		dietaryTagsJSON = []byte("[]")
	}

	var categoryId any
	if dishPayload.CategoryId == "" {
		categoryId = nil
	} else {
		categoryId = dishPayload.CategoryId
	}

	query := "UPDATE dishes SET category_id = ?, name = ?, description = ?, price = ?, image_url = ?, dietary_tags = ?, is_available = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND restaurant_id = ?"
	result, execErr := db.Client().Exec(query,
		categoryId,
		dishPayload.Name,
		dishPayload.Description,
		dishPayload.Price,
		dishPayload.ImageURL,
		dietaryTagsJSON,
		dishPayload.IsAvailable,
		dishPayload.Id,
		dishPayload.RestaurantId,
	)
	if execErr != nil {
		logger.Error("Dish Repository :: Error while updating dish :: ", execErr)
		return nil
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil {
		logger.Error("Dish Repository :: Error while updating dish affectedRows :: ", affectedRowsError)
		return nil
	}
	if affectedRows == 0 {
		logger.Error("Dish Repository :: No dish updated for id :: ", dishPayload.Id)
		return nil
	}
	return GetDishById(dishPayload.Id)
}

func GetDishById(dishId string) *models.Dish {
	if dishId == "" {
		return nil
	}
	query := "SELECT id, restaurant_id, category_id, name, description, price, image_url, dietary_tags, is_available, created_by, created_at, updated_at FROM dishes WHERE id = ? LIMIT 1"
	var dish models.Dish
	var categoryID sql.NullString
	var imageURL sql.NullString
	var createdBy sql.NullString
	var description sql.NullString
	var dietaryTagsJSON []byte
	err := db.Client().QueryRow(query, dishId).Scan(
		&dish.Id,
		&dish.RestaurantId,
		&categoryID,
		&dish.Name,
		&description,
		&dish.Price,
		&imageURL,
		&dietaryTagsJSON,
		&dish.IsAvailable,
		&createdBy,
		&dish.CreatedAt,
		&dish.UpdatedAt,
	)
	if err != nil {
		logger.Error("Dish Repository :: Error while fetching dish by id :: ", err)
		return nil
	}
	if categoryID.Valid {
		dish.CategoryId = categoryID.String
	}
	if imageURL.Valid {
		dish.ImageURL = imageURL.String
	}
	if createdBy.Valid {
		dish.CreatedBy = createdBy.String
	}
	if description.Valid {
		dish.Description = description.String
	}
	dish.DietaryTags = []string{}
	if len(dietaryTagsJSON) > 0 {
		_ = json.Unmarshal(dietaryTagsJSON, &dish.DietaryTags)
	}
	return &dish
}

func ListAvailableDishesByRestaurantId(restaurantId string) []models.Dish {
	dishes := []models.Dish{}
	if restaurantId == "" {
		return dishes
	}
	query := "SELECT id, restaurant_id, category_id, name, description, price, image_url, dietary_tags, is_available, created_by, created_at, updated_at FROM dishes WHERE restaurant_id = ? AND is_available = 1 ORDER BY name ASC"
	rows, err := db.Client().Query(query, restaurantId)
	if err != nil {
		logger.Error("Dish Repository :: Error while listing available dishes :: ", err)
		return dishes
	}
	defer rows.Close()

	for rows.Next() {
		var dish models.Dish
		var categoryID sql.NullString
		var imageURL sql.NullString
		var createdBy sql.NullString
		var description sql.NullString
		var dietaryTagsJSON []byte
		scanErr := rows.Scan(
			&dish.Id,
			&dish.RestaurantId,
			&categoryID,
			&dish.Name,
			&description,
			&dish.Price,
			&imageURL,
			&dietaryTagsJSON,
			&dish.IsAvailable,
			&createdBy,
			&dish.CreatedAt,
			&dish.UpdatedAt,
		)
		if scanErr != nil {
			logger.Error("Dish Repository :: Error while scanning available dish :: ", scanErr)
			continue
		}
		if categoryID.Valid {
			dish.CategoryId = categoryID.String
		}
		if imageURL.Valid {
			dish.ImageURL = imageURL.String
		}
		if createdBy.Valid {
			dish.CreatedBy = createdBy.String
		}
		if description.Valid {
			dish.Description = description.String
		}
		dish.DietaryTags = []string{}
		if len(dietaryTagsJSON) > 0 {
			_ = json.Unmarshal(dietaryTagsJSON, &dish.DietaryTags)
		}
		dishes = append(dishes, dish)
	}
	return dishes
}

func CountDishesByRestaurantId(restaurantId string) int {
	if restaurantId == "" {
		return 0
	}
	query := "SELECT COUNT(*) FROM dishes WHERE restaurant_id = ?"
	var count int
	err := db.Client().QueryRow(query, restaurantId).Scan(&count)
	if err != nil {
		logger.Error("Dish Repository :: Error while counting dishes :: ", err)
		return 0
	}
	return count
}

func ListDishesByRestaurantId(restaurantId string, categoryId string) []models.Dish {
	dishes := []models.Dish{}
	if restaurantId == "" {
		return dishes
	}

	var rows *sql.Rows
	var err error
	if categoryId == "" {
		query := "SELECT id, restaurant_id, category_id, name, description, price, image_url, dietary_tags, is_available, created_by, created_at, updated_at FROM dishes WHERE restaurant_id = ? ORDER BY name ASC"
		rows, err = db.Client().Query(query, restaurantId)
	} else {
		query := "SELECT id, restaurant_id, category_id, name, description, price, image_url, dietary_tags, is_available, created_by, created_at, updated_at FROM dishes WHERE restaurant_id = ? AND category_id = ? ORDER BY name ASC"
		rows, err = db.Client().Query(query, restaurantId, categoryId)
	}
	if err != nil {
		logger.Error("Dish Repository :: Error while listing dishes :: ", err)
		return dishes
	}
	defer rows.Close()

	for rows.Next() {
		var dish models.Dish
		var categoryID sql.NullString
		var imageURL sql.NullString
		var createdBy sql.NullString
		var description sql.NullString
		var dietaryTagsJSON []byte

		scanErr := rows.Scan(
			&dish.Id,
			&dish.RestaurantId,
			&categoryID,
			&dish.Name,
			&description,
			&dish.Price,
			&imageURL,
			&dietaryTagsJSON,
			&dish.IsAvailable,
			&createdBy,
			&dish.CreatedAt,
			&dish.UpdatedAt,
		)
		if scanErr != nil {
			logger.Error("Dish Repository :: Error while scanning dish :: ", scanErr)
			continue
		}
		if categoryID.Valid {
			dish.CategoryId = categoryID.String
		}
		if imageURL.Valid {
			dish.ImageURL = imageURL.String
		}
		if createdBy.Valid {
			dish.CreatedBy = createdBy.String
		}
		if description.Valid {
			dish.Description = description.String
		}
		dish.DietaryTags = []string{}
		if len(dietaryTagsJSON) > 0 {
			_ = json.Unmarshal(dietaryTagsJSON, &dish.DietaryTags)
		}
		dishes = append(dishes, dish)
	}
	return dishes
}
