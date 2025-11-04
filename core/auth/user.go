package auth

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type IUser interface {
	GetId() uint
	GetEmail() string
	GetPasswordHash() string
}

type User struct {
	Id           uint   `gorm:"primaryKey"`
	Email        string `gorm:"uniqueIndex"`
	PasswordHash string
}

func (u *User) GetId() uint {
	return u.Id
}

func (u *User) GetEmail() string {
	return u.Email
}

func (u *User) GetPasswordHash() string {
	return u.PasswordHash
}

// FindUserByEmail retrieves a user by email or returns an error if not found.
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
