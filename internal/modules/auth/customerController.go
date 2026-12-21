package auth

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"restro-pos/internal/core/config"
	"restro-pos/internal/core/logger"
	"restro-pos/internal/core/redis"
	"restro-pos/internal/core/repository"
	"restro-pos/internal/core/response"
	"time"

	"github.com/gin-gonic/gin"
)

func customerLogin(context *gin.Context) {
	phone := context.PostForm("phone")
	country_code := context.PostForm("country_code")
	name := context.PostForm("name")

	if phone == "" || country_code == "" {
		response.Error(context, 400, "phone and phone_country_code is required", nil)
		return
	}

	customer := GetOrCreateCustomer(phone, country_code, name)

	if customer == nil {
		response.Error(context, 500, "Unable to generate OTP.", nil)
		return
	}
	cacheOTPKey := redis.GetRedisKey(config.AuthModule, fmt.Sprintf("customerOTP#%s%s", phone, customer.PhoneCountryCode))
	cachedResult := redis.GetValueAndTTL(context, cacheOTPKey)
	if cachedResult.IsExists {
		ttl := cachedResult.TTL
		if ttl.Seconds() > 0 {
			response.Success(context, 200, fmt.Sprintf("Please wait for %s seconds to resend OTP.", cachedResult.TTL.Seconds()), map[string]any{
				"otp":         cachedResult.Value,
				"status_code": "OTP_EXISTS",
			})
			return
		}
	}
	randomValue, _ := rand.Int(rand.Reader, big.NewInt(1000000))
	otpValue := fmt.Sprintf("%06d", randomValue.Int64())

	redis.Client().Set(context, cacheOTPKey, otpValue, time.Second*60)
	logger.Info("OTP generated successfully.", map[string]any{
		"otp":         otpValue,
		"status_code": "OTP_SENT",
	})
	response.Success(context, 200, "OTP generated successfully.", map[string]any{
		"otp":         otpValue,
		"status_code": "OTP_SENT",
	})

}

func verifyCustomerOTP(context *gin.Context) {
	phone := context.PostForm("phone")
	country_Code := context.PostForm("country_code")
	code := context.PostForm("code")

	if phone == "" || country_Code == "" || code == "" {
		response.Error(context, 400, "phone, phone_country_code and code is required.", nil)
		return
	}
	cacheOTPKey := redis.GetRedisKey(config.AuthModule, fmt.Sprintf("customerOTP#%s%s", phone, country_Code))
	cachedResult, cacheResultError := redis.Client().Get(context, cacheOTPKey).Result()
	if cacheResultError != nil || cachedResult != code {
		response.Error(context, 401, "Invalid OTP.", nil)
		return
	}
	customer := GetCustomerByPhone(phone, country_Code)
	if customer == nil {
		response.Error(context, 404, "User not exists.", nil)
		return
	}
	if customer.Status == "UNVERIFIED" {
		customer.Status = "VERIFIED"
		repository.UpdateCustomer(*customer)
	}
	token := GenerateCustomerAuthToken(*customer)
	if token == "" {
		response.Error(context, 500, "Error while verifying OTP.", nil)
		return
	}
	response.Success(context, 200, "User logged in successfully.", map[string]any{
		"token": token,
		"name":  customer.Name,
	})
}
