package models

import (
	"errors"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/driver/database"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string
	Active       bool `json:"active"`
}

func (u *User) GetById(id uint) (auth.IUser, error) {
	var user User
	err := database.DB.Where("id = ?", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &user, nil
}

func (u *User) GetByEmail(email string) (auth.IUser, error) {
	var user User
	err := database.DB.Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &user, nil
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
