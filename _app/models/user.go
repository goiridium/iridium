package models

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string
	Active       bool `json:"active"`
}

func (u *User) GetId() uint {
	return u.ID
}

func (u *User) GetEmail() string {
	return u.Email
}

func (u *User) GetPasswordHash() string {
	return u.PasswordHash
}

func FindUserByEmail(db *gorm.DB, email string) (*User, error) {
	var user User
	err := db.Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &User{}, err
	}
	return &user, err
}

// CheckPassword compares a plaintext password against a bcrypt hash.
func CheckPassword(password string, hashed string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password))
	return err == nil
}
