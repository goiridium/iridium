package models

import (
	"errors"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/driver/database"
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

func (u *User) GetById(id string) (auth.IUser, error) {
	var user User
	err := database.DB.Where("id = ?", u.ID).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &user, nil
}

func (u *User) GetByEmail(email string) (auth.IUser, error) {
	var user User
	err := database.DB.Where("email = ?", u.Email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &user, nil
}

func (u *User) ComparePassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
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
