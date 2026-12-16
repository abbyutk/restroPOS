package repository

import (
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"

	"github.com/google/uuid"
)

func AddNewRestaurant(restaurantPayload models.Restaurant) *models.Restaurant {
	query := "Insert into restaurants (id, created_by, name, slug, phone, phone_country_code, street_address_1, street_address_2, city, zip_code, province, landmark, country_Code, currency, tax_rate_bps, onboarding_step, is_published) values (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)"
	result, err := db.Client().Exec(query,
		restaurantPayload.Id,
		restaurantPayload.CreatedBy,
		restaurantPayload.Name,
		restaurantPayload.Slug,
		restaurantPayload.Phone,
		restaurantPayload.PhoneCountryCode,
		restaurantPayload.StreetAddress1,
		restaurantPayload.StreetAddress2,
		restaurantPayload.City,
		restaurantPayload.ZipCode,
		restaurantPayload.Province,
		restaurantPayload.Landmark,
		restaurantPayload.CountryCode,
		restaurantPayload.Currency,
		restaurantPayload.TaxRateBps,
		restaurantPayload.OnboardingStep,
		false,
	)
	if err != nil {
		logger.Error("Restaurant Repository :: Error while adding restaurant :: ", err)
		return nil
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil || affectedRows == 0 {
		logger.Error("Restaurant Repository :: Error while adding restaurant affectedRowsError :: ", affectedRowsError)
		return nil
	}
	return &restaurantPayload
}

func AddRestaurantMember(restaurantId string, userId string, role string) bool {
	query := "INSERT INTO restaurant_members (id, restaurant_id, user_id, role, status, added_by) VALUES (?, ?, ?, ?, 'active', ?)"
	result, err := db.Client().Exec(query, uuid.New().String(), restaurantId, userId, role, userId)
	if err != nil {
		logger.Error("Restaurant Repository :: Error while adding restaurant member :: ", err)
		return false
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil || affectedRows == 0 {
		logger.Error("Restaurant Repository :: Error while adding restaurant member affectedRows :: ", affectedRowsError)
		return false
	}
	return true
}

func IsRestaurantMember(userId string, restaurantId string) bool {
	if userId == "" || restaurantId == "" {
		return false
	}
	query := "SELECT id FROM restaurant_members WHERE user_id = ? AND restaurant_id = ? AND status = 'active' LIMIT 1"
	var memberId string
	err := db.Client().QueryRow(query, userId, restaurantId).Scan(&memberId)
	if err != nil {
		return false
	}
	return memberId != ""
}

func ListRestaurantsForMember(userId string) []models.Restaurant {
	restaurants := []models.Restaurant{}
	if userId == "" {
		return restaurants
	}
	query := `
		SELECT r.id, r.created_by, r.name, r.slug, r.phone, r.phone_country_code,
			r.street_address_1, r.street_address_2, r.city, r.zip_code, r.province, r.landmark,
			r.country_code, r.currency, r.tax_rate_bps, r.onboarding_step, r.is_published,
			r.created_at, r.updated_at
		FROM restaurants r
		INNER JOIN restaurant_members rm ON rm.restaurant_id = r.id
		WHERE rm.user_id = ? AND rm.status = 'active'
		ORDER BY r.created_at DESC`
	rows, err := db.Client().Query(query, userId)
	if err != nil {
		logger.Error("Restaurant Repository :: Error while listing restaurants for member :: ", err)
		return restaurants
	}
	defer rows.Close()

	for rows.Next() {
		var restaurant models.Restaurant
		scanErr := rows.Scan(
			&restaurant.Id,
			&restaurant.CreatedBy,
			&restaurant.Name,
			&restaurant.Slug,
			&restaurant.Phone,
			&restaurant.PhoneCountryCode,
			&restaurant.StreetAddress1,
			&restaurant.StreetAddress2,
			&restaurant.City,
			&restaurant.ZipCode,
			&restaurant.Province,
			&restaurant.Landmark,
			&restaurant.CountryCode,
			&restaurant.Currency,
			&restaurant.TaxRateBps,
			&restaurant.OnboardingStep,
			&restaurant.IsPublished,
			&restaurant.CreatedAt,
			&restaurant.UpdatedAt,
		)
		if scanErr != nil {
			logger.Error("Restaurant Repository :: Error while scanning restaurant :: ", scanErr)
			continue
		}
		restaurants = append(restaurants, restaurant)
	}
	return restaurants
}
