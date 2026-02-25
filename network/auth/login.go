package auth

import (
	"errors"
	"math/rand"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTooManyAttempts    = errors.New("too many login attempts")

	dummyHash []byte
)

const (
	maxPasswordLength = 1024
	sessionMaxAge     = 8 * 60 * 60 // 8 hours
	bcryptCost        = 14
)

func init() {
	h, err := bcrypt.GenerateFromPassword(
		[]byte("iridium-dummy-"+uuid.New().String()),
		bcryptCost,
	)
	if err != nil {
		panic("failed to initialize auth dummy hash")
	}
	dummyHash = h
}

func loginTimebox() time.Duration {
	jitter := time.Duration(rand.Int63n(int64(100 * time.Millisecond)))
	return 500*time.Millisecond + jitter
}

func LoginUser(w http.ResponseWriter, r *http.Request, email, password string) (auth.IUser, error) {
	start := time.Now()
	box := loginTimebox()
	defer func() {
		if elapsed := time.Since(start); elapsed < box {
			time.Sleep(box - elapsed)
		}
	}()

	// Guard against bcrypt truncation DoS
	if len(password) > maxPasswordLength {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte("wrong"))
		return nil, ErrInvalidCredentials
	}

	userType := auth.UserFactory()
	user, err := userType.GetByEmail(email)
	if err != nil {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte("wrong"))
		return nil, ErrInvalidCredentials
	}

	if !ComparePassword(user.GetPasswordHash(), password) {
		return nil, ErrInvalidCredentials
	}

	// Destroy old session
	old, err := auth.Store.Get(r, "iridium-session")
	if err == nil {
		old.Options.MaxAge = -1
		_ = old.Save(r, w)
	}

	// Create fresh session
	session, _ := auth.Store.New(r, "iridium-session")
	session.Values = map[interface{}]interface{}{}
	session.Values["user_id"] = user.GetId()
	session.Values["created_at"] = time.Now().Unix()
	session.Values["expires_at"] = time.Now().Add(sessionMaxAge * time.Second).Unix()
	session.Options = &sessions.Options{
		// TODO - domain?
		MaxAge:   sessionMaxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
	}
	_ = session.Save(r, w)

	return user, nil
}

func ComparePassword(hashedPassword, plainPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword)) == nil
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	return string(b), err
}
