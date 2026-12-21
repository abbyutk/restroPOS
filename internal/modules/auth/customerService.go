package auth

import (
	"fmt"
	"math/rand/v2"
	"restro-pos/internal/core/config"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
	"restro-pos/internal/core/repository"
)

func GetCustomerByPhone(phone string, phoneCountryCode string) *models.Customer {
	return repository.GetCustomerByPhone(phone, phoneCountryCode)
}

func GetOrCreateCustomer(phone string, phoneCountryCode string, name string) *models.Customer {

	//Step 1 :: Check if user already exists
	existingCustomer := GetCustomerByPhone(phone, phoneCountryCode)

	//Step 2 :: if not exists create user
	if existingCustomer == nil {
		existingCustomer = CreateCustomer(phone, phoneCountryCode, name)
	}
	return existingCustomer
}

func CreateCustomer(phone string, phoneCountryCode string, name string) *models.Customer {
	customerName := name
	if customerName == "" {
		anaonymounsNameIndex := rand.IntN(5) + 1
		customerName = fmt.Sprintf("anonymous_%s", config.AnonymounsNamePool[anaonymounsNameIndex])
	}
	customer := &models.Customer{
		Name:             customerName,
		Phone:            phone,
		PhoneCountryCode: phoneCountryCode,
	}
	customer = repository.CreateCustomer(*customer)
	if customer == nil {
		logger.Error("Customer service :: Error while creating new customer (repo error)")
		return nil
	}
	return customer
}
