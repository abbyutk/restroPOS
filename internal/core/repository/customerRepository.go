package repository

import (
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/models"
	"time"
)

func GetCustomerByPhone(phone string, phoneCountryCode string) *models.Customer {
	query := "Select customer_id, customer_name, customer_phone, phone_country_code, created_at, updated_at, last_logged_in_time, user_status, is_active from customers where customer_phone = ? and phone_country_code = ?"
	var customer models.Customer
	customerError := db.Client().QueryRow(query, phone, phoneCountryCode).Scan(
		&customer.Id,
		&customer.Name,
		&customer.Phone,
		&customer.PhoneCountryCode,
		&customer.CreatedAt,
		&customer.UpdatedAt,
		&customer.LastLoggedInAt,
		&customer.Status,
		&customer.IsActive,
	)
	if customerError != nil {
		logger.Error("Customer Repository :: Error while fetching customer details by phone :: ", customerError)
		return nil
	}

	return &customer
}

func CreateCustomer(customer models.Customer) *models.Customer {
	query := "Insert into customers (customer_name, customer_phone, phone_country_code) values (?, ?, ?)"
	result, error := db.Client().Exec(query, customer.Name, customer.Phone, customer.PhoneCountryCode)
	if error != nil {
		logger.Error("Customer Repository :: Error while inserting customer :: ", error)
		return nil
	}
	lastInsertId, lastInsertIdError := result.LastInsertId()
	if lastInsertIdError != nil {
		logger.Error("Customer Repository :: Error while inserting customer (last insert id error) :: ", lastInsertIdError)
		return nil
	}
	customer.Id = string(lastInsertId)
	return &customer
}

func UpdateCustomer(customer models.Customer) *models.Customer {
	query := "Update customers set customer_name = ?, last_logged_in_time = ?, user_status = ? where customer_id = ?"
	result, error := db.Client().Exec(query, customer.Name, time.Now(), customer.Status, customer.Id)
	if error != nil {
		logger.Error("Customer Repository :: Error while inserting customer :: ", error)
		return nil
	}
	lastInsertId, lastInsertIdError := result.LastInsertId()
	if lastInsertIdError != nil {
		logger.Error("Customer Repository :: Error while inserting customer (last insert id error) :: ", lastInsertIdError)
		return nil
	}
	customer.Id = string(lastInsertId)
	return &customer
}
