package repository

import (
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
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
	lastInsertedId, lastInsertedIdError := result.LastInsertId()
	_, affectedRowsError := result.RowsAffected()

	if lastInsertedIdError != nil || affectedRowsError != nil {
		logger.Error("Restaurant Repository :: Error while adding restaurant lastInsertedIdError :: ", lastInsertedIdError, " :: affectedRowsError :: ", affectedRowsError)
		return nil
	}
	restaurantPayload.Id = string(lastInsertedId)
	return &restaurantPayload
}
