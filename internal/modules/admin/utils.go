package admin

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"restro-pos/internal/core/logger"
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

func ValidateImage(file *multipart.FileHeader, fieldName string, min int64, max int64, allowedMimeTypeList map[string]bool, isRequired bool) string {
	minString := fmt.Sprintf(" Min: %d MB", min)
	maxString := fmt.Sprintf(" Max: %d MB", max)
	requiredText := fmt.Sprintf("%s is required. ", fieldName)
	if min < 1 {
		minString = ""
	}
	if max < 1 {
		maxString = ""
	}

	fullErrorMessage := fmt.Sprintf("Please upload a valid file. %s Supported file types are %+v. File size should be %s%s", requiredText, allowedMimeTypeList, minString, maxString)

	if (max > 0 && file.Size > (max*1024*1024)) || (min > 0 && file.Size < (min*1024*1024)) {
		logger.Error("Allowed file size error for uploaded file. File size is :: ", file.Size)
		return fullErrorMessage
	}

	fileSource, fileSourceErr := file.Open()
	if fileSourceErr != nil {
		logger.Error("Error while opening file :: error :: ", fileSourceErr)
		return fullErrorMessage
	}
	defer fileSource.Close()

	buffer := make([]byte, 512)

	fileBuffer, fileBufferError := fileSource.Read(buffer)

	if fileBufferError != nil && fileBufferError != io.EOF {
		logger.Error("Error while buffering file :: error :: ", fileBufferError, " :: EOF status :: ", fileBufferError != io.EOF)
		return fullErrorMessage
	}

	mimeType := http.DetectContentType(buffer[:fileBuffer])
	isFileMimeTypeAllowed := allowedMimeTypeList[mimeType]

	if !isFileMimeTypeAllowed {
		logger.Error("Mime type is not allowed :: Uploaded file mime type :: ", mimeType)
		return fullErrorMessage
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
	allowedMimeTypeList := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}
	errorList = appendValue(errorList, ValidateString(dishPayload.RestaurantId, "Restaurant Id", 1, -1, true), false)
	errorList = appendValue(errorList, ValidateString(dishPayload.Name, "Name", 2, 120, true), false)
	errorList = appendValue(errorList, ValidateImage(dishPayload.Image, "Dish image", -1, 10, allowedMimeTypeList, true), false)
	if dishPayload.Price < 0 {
		errorList = append(errorList, "Price must be greater than or equal to 0")
	}
	return errorList
}

func ValidateUpdateDishRequestPayload(dishPayload models.Dish) []string {
	errorList := []string{}
	allowedMimeTypeList := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
	}
	errorList = appendValue(errorList, ValidateString(dishPayload.Id, "Dish Id", 1, -1, true), false)
	errorList = appendValue(errorList, ValidateString(dishPayload.RestaurantId, "Restaurant Id", 1, -1, true), false)
	errorList = appendValue(errorList, ValidateString(dishPayload.Name, "Name", 2, 120, true), false)
	if dishPayload.Image != nil {
		errorList = appendValue(errorList, ValidateImage(dishPayload.Image, "Dish image", -1, 10, allowedMimeTypeList, false), false)
	}
	if dishPayload.Price < 0 {
		errorList = append(errorList, "Price must be greater than or equal to 0")
	}
	return errorList
}

func ValidateAddTableRequestPayload(tablePayload models.Table) []string {
	errorList := []string{}
	errorList = appendValue(errorList, ValidateString(tablePayload.RestaurantId, "Restaurant Id", 1, -1, true), false)
	errorList = appendValue(errorList, ValidateString(tablePayload.TableNumber, "Table Number", 1, 20, true), false)
	return errorList
}

func ValidateUpdateTableRequestPayload(tablePayload models.Table) []string {
	errorList := []string{}
	errorList = appendValue(errorList, ValidateString(tablePayload.Id, "Table Id", 1, -1, true), false)
	errorList = appendValue(errorList, ValidateString(tablePayload.RestaurantId, "Restaurant Id", 1, -1, true), false)
	errorList = appendValue(errorList, ValidateString(tablePayload.TableNumber, "Table Number", 1, 20, true), false)
	return errorList
}
