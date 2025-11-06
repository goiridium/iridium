package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/logger"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// Fixed delay to mitigate timing attacks.
const loginTimebox = 350 * time.Millisecond

func LoginUser(w http.ResponseWriter, r *http.Request, email, password string) (auth.IUser, error) {
	start := time.Now()
	defer func() {
		elapsed := time.Since(start)
		if elapsed < loginTimebox {
			time.Sleep(loginTimebox - elapsed)
		}
	}()

	userType := auth.UserFactory()
	user, err := userType.GetByEmail(email)
	if err != nil {
		logger.Debug("Invalid email for user %s", email)
		// Dummy bcrypt check to avoid timing attacks
		dummyHash := "$2a$10$7EqJtq98hPqEX7fNZaFWoO6qfL1bHy4p6tYjX1vXK1P3UjE4iY/EG"
		_ = ComparePassword(dummyHash, dummyHash)
		return nil, ErrInvalidCredentials
	}

	if !ComparePassword(user.GetPasswordHash(), password) {
		logger.Debug("Invalid password for user %d", user.GetId())
		return nil, ErrInvalidCredentials
	}

	// Set Gorilla session
	session, _ := core.Store.Get(r, "iridium-session")
	logger.Debug("Found user id during login of %d", user.GetId())
	session.Values["user_id"] = user.GetId()
	logger.Debug("Setting user id to %d", session.Values["user_id"])
	err = session.Save(r, w)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func ComparePassword(hashedPassword string, plainPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	return err == nil
}
