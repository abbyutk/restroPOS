package admin

import (
	"fmt"
	"restro-pos/internal/core/models"
	"strconv"
	"strings"
)

func ValidateString(value string, fieldName string, min int, max int, isRequired bool) string {
	minString := fmt.Sprintf(" ,must be min of %d chars", min)
	maxString := fmt.Sprintf(" ,maximun of %d chars", max)
	requiredText := " is required "
	if min < 1 {
		minString = ""
	}
	if max < 1 {
		maxString = ""
	}
	if (isRequired && value == "") || len(value) < min || (max > 0 && len(value) > max) {
		return fmt.Sprintf("%s%s%s%s", fieldName, requiredText, minString, maxString)
	}

	return ""
}

func appendValue(list []string, value string, isEmptyAllowed bool) []string {
	if !isEmptyAllowed && strings.TrimSpace(value) == "" {
		return list
	}
	return append(list, value)
}

func ValidateAddRestaurantRequestPayload(restroPayload models.Restaurant) []string {
	errorList := []string{}

	errorList = appendValue(errorList, ValidateString(restroPayload.Phone, "Phone", 5, -1, true), false)
	errorList = appendValue(errorList, ValidateString(restroPayload.Name, "Name", 3, -1, true), false)
	errorList = appendValue(errorList, ValidateString(restroPayload.City, "City", 3, -1, true), false)
	errorList = appendValue(errorList, ValidateString(restroPayload.CountryCode, "Country Code", 2, -1, true), false)
	errorList = appendValue(errorList, ValidateString(restroPayload.Province, "Province", 3, -1, true), false)
	errorList = appendValue(errorList, ValidateString(restroPayload.Landmark, "Landmark", 3, -1, true), false)
	errorList = appendValue(errorList, ValidateString(restroPayload.StreetAddress1, "StreetAddress1", 3, -1, true), false)
	errorList = appendValue(errorList, ValidateString(restroPayload.StreetAddress1, "StreetAddress2", 3, -1, false), false)
	errorList = appendValue(errorList, ValidateString(restroPayload.ZipCode, "Zip Code", 3, -1, true), false)

	phoneCountryCode, phoneCountryCodeError := strconv.ParseInt(restroPayload.PhoneCountryCode, 10, 64)
	if phoneCountryCodeError != nil || phoneCountryCode <= 0 {
		errorList = append(errorList, "Phone number is required and must be greater than 0")
	}
	taxRate := restroPayload.TaxRateBps
	if taxRate < 0 || taxRate > 10000 {
		errorList = append(errorList, "Tax Rate should be between 0-100% inclusive range")
	}
	return errorList
}

func ValidateAddCategoryRequestPayload(categoryPayload models.Category) []string {
	errorList := []string{}
	errorList = appendValue(errorList, ValidateString(categoryPayload.RestaurantId, "Restaurant Id", 1, -1, true), false)
	errorList = appendValue(errorList, ValidateString(categoryPayload.Name, "Name", 2, 60, true), false)
	return errorList
}

func ValidateAddDishRequestPayload(dishPayload models.Dish) []string {
	errorList := []string{}
	errorList = appendValue(errorList, ValidateString(dishPayload.RestaurantId, "Restaurant Id", 1, -1, true), false)
	errorList = appendValue(errorList, ValidateString(dishPayload.Name, "Name", 2, 120, true), false)
	if dishPayload.Price < 0 {
		errorList = append(errorList, "Price must be greater than or equal to 0")
	}
	return errorList
}
