package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	bootstrapAuth "github.com/iridiumgo/iridium/core/auth"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// Fixed delay to mitigate timing attacks.
const loginTimebox = 350 * time.Millisecond

func LoginUser(w http.ResponseWriter, r *http.Request, email, password string) (bootstrapAuth.IUser, error) {
	start := time.Now()
	defer func() {
		elapsed := time.Since(start)
		if elapsed < loginTimebox {
			time.Sleep(loginTimebox - elapsed)
		}
	}()
	auth.IUser{}

	//GetUserFactory
	//user, err := auth.FindUserByEmail(db, email)
	//if err != nil {
	//	// Dummy bcrypt check to avoid timing attacks
	//	dummyHash := "$2a$10$7EqJtq98hPqEX7fNZaFWoO6qfL1bHy4p6tYjX1vXK1P3UjE4iY/EG"
	//	_ = auth.CheckPassword(password, dummyHash)
	//	return nil, ErrInvalidCredentials
	//}
	//
	//if !auth.CheckPassword(password, user.PasswordHash) {
	//	return nil, ErrInvalidCredentials
	//}
	//
	//// Set Gorilla session
	//session, _ := store.Get(r, "iridium-session")
	//logger.Debug("Found user id during login of %d", user.GetId())
	//session.Values["user_id"] = user.GetId()
	//logger.Debug("Setting user id to %d", session.Values["user_id"])
	//err = session.Save(r, w)
	//if err != nil {
	//	return nil, err
	//}

	return user, nil
}
