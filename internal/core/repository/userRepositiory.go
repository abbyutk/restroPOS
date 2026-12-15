package repository

import (
	"restro-pos/internal/core/db"
	"restro-pos/internal/core/models"
	"time"
)

func GetUserWithEmailOrPhone(email string, phone string) *models.User {
	if email == "" {
		return nil
	}

	var user models.User
	query := "select id, name, email, phone, password_hash from users where email = ? or phone = ?"
	err := db.Client().QueryRow(query, email, phone).Scan(&user.UserId, &user.Name, &user.Email, &user.PasswordHash, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil
	}
	return &user
}

func CreateUser(email string, phone string, passwordHash string, name string) (string, bool) {
	query := "insert into users (email, phone, password_hash, name, is_active, created_at, updated_at)values(?,?,?,?,?,?,?)"
	currentTime := time.Now().UTC()
	result, err := db.Client().Exec(query, email, phone, passwordHash, name, true, currentTime, currentTime)
	if err != nil {
		return "", false
	}
	lastInsertedId, lastInsertedError := result.LastInsertId()
	affectedRows, affectedRowsError := result.RowsAffected()

	if lastInsertedError != nil || affectedRowsError != nil {
		return "", false
	}
	return string(lastInsertedId), int(affectedRows) > 0
}
