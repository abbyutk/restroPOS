package repository

import (
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
)

func GetCountryByCode(countryCode string) *models.Country {
	query := "Select id, country_name, country_code, country_currency, country_currency_code from country where country_code = ?"
	var country models.Country
	err := db.Client().QueryRow(query, countryCode).Scan(&country.Id, &country.Name, &country.Code, &country.Currency, &country.CurrencyCode)
	if err != nil {
		logger.Error("Country Repositiory :: Error while fetching country by country code :: ", err)
		return nil
	}
	return &country
}
