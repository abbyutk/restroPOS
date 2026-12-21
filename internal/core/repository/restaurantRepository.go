package repository

import (
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
	"time"

	"github.com/google/uuid"
)

func AddNewRestaurant(restaurantPayload models.Restaurant) *models.Restaurant {
	query := "Insert into restaurants (id, created_by, name, slug, phone, phone_country_code, street_address_1, street_address_2, city, zip_code, province, landmark, country_Code, currency, tax_rate_bps, onboarding_step, is_published, updated_at) values (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)"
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
		time.Now().UTC(),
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

func GetRestaurantById(restaurantId string) *models.Restaurant {
	if restaurantId == "" {
		logger.Error("Restaurant Repository :: Please provide a correct restaurant id.")
		return nil
	}
	query := `
		SELECT id, created_by, name, slug, phone, phone_country_code,
			street_address_1, street_address_2, city, zip_code, province, landmark,
			country_code, currency, tax_rate_bps, onboarding_step, is_published,
			created_at, updated_at
		FROM restaurants WHERE id = ? LIMIT 1`
	var restaurant models.Restaurant
	err := db.Client().QueryRow(query, restaurantId).Scan(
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
	if err != nil {
		logger.Error("Restaurant Repository :: Error while fetching restaurant by id :: ", err)
		return nil
	}
	return &restaurant
}

func UpdateOnboardingStep(restaurantId string, step string) bool {
	if restaurantId == "" || step == "" {
		return false
	}
	query := "UPDATE restaurants SET onboarding_step = ?, updated_at = ? WHERE id = ? AND onboarding_step <> 'completed'"
	result, err := db.Client().Exec(query, step, time.Now().UTC(), restaurantId)
	if err != nil {
		logger.Error("Restaurant Repository :: Error while updating onboarding step :: ", err)
		return false
	}
	affectedRows, affectedRowsError := result.RowsAffected()
	if affectedRowsError != nil {
		logger.Error("Restaurant Repository :: Error while updating onboarding step affectedRows :: ", affectedRowsError)
		return false
	}
	return affectedRows > 0
}

func ListNearbyRestaurant(lat string, lng string) []models.Restaurant {
	var outletList []models.Restaurant
	query := "select id, name, slug, street_address_1, street_address_2, landmark, city, province, zip_code, country_code, currency from restaurants where is_published = ?"
	rowList, queryError := db.Client().Query(query, 1)
	if queryError != nil {
		logger.Error("Outlet service :: Error while listing restro as per location.")
		return outletList
	}

	for rowList.Next() {
		var reaturantDetails models.Restaurant
		restaurantRowScanError := rowList.Scan(
			&reaturantDetails.Id,
			&reaturantDetails.Name,
			&reaturantDetails.City,
			&reaturantDetails.CountryCode,
			&reaturantDetails.Currency,
			&reaturantDetails.StreetAddress1,
			&reaturantDetails.StreetAddress2,
			&reaturantDetails.Landmark,
			&reaturantDetails.Province,
			&reaturantDetails.ZipCode,
			&reaturantDetails.Slug,
		)

		if restaurantRowScanError != nil {
			logger.Error("Restro repository:: Error while parsing restaurant from db :: ", restaurantRowScanError)
			continue
		}
		outletList = append(outletList, reaturantDetails)
	}
	return outletList
}

func ListRestaurantsForMember(userId string) []models.Restaurant {
	restaurants := []models.Restaurant{}
	if userId == "" {
		return restaurants
	}
	logger.Info("Fetching restaurants with userID :: ", userId)
	query := `
		SELECT restaurants.id, restaurants.created_by, restaurants.name, restaurants.slug, restaurants.phone, restaurants.phone_country_code,
			restaurants.street_address_1, restaurants.street_address_2, restaurants.city, restaurants.zip_code, restaurants.province, restaurants.landmark,
			restaurants.country_code, restaurants.currency, restaurants.tax_rate_bps, restaurants.onboarding_step, restaurants.is_published,
			restaurants.created_at, restaurants.updated_at
		FROM restaurants
		INNER JOIN restaurant_members rm ON rm.restaurant_id = restaurants.id
		WHERE rm.user_id = ? AND rm.status = 'active'
		ORDER BY restaurants.created_at DESC`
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
