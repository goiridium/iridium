// Package password hashes the passwords Iridium's own sign-in checks
// (sessionguard), with bcrypt.
package password

import "golang.org/x/crypto/bcrypt"

// Cost is the bcrypt cost of the hashes Hash makes. A check at cost 12 takes
// about a quarter of a second of one CPU; hashes made at another cost still
// check.
const Cost = 12

// MaxLength is the longest password checked. bcrypt reads only the first 72
// bytes, and a longer password would cost the server more to refuse.
const MaxLength = 1024

// Hash hashes a password for storing.
func Hash(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), Cost)
	return string(b), err
}

// Matches reports whether password is the one hash was made from.
func Matches(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// Outdated reports whether hash was made at another cost than Hash's, so the
// password it was made from should be hashed again once it is known.
func Outdated(hash string) bool {
	cost, err := bcrypt.Cost([]byte(hash))
	return err == nil && cost != Cost
}
