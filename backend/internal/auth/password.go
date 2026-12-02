// Package auth contains password hashing (bcrypt) and login tokens (JWT).
package auth

import "golang.org/x/crypto/bcrypt"

// bcrypt only looks at the first 72 bytes of a password, so longer ones are
// rejected instead of being silently cut.
const (
	MinPasswordLength = 8
	MaxPasswordLength = 72
)

// HashPassword turns a plain password into a bcrypt hash to store in the DB.
// bcrypt is slow on purpose and adds a random salt, so the same password
// gives a different hash every time and guessing is expensive.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// CheckPassword reports whether password matches the stored bcrypt hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyHash is compared against when a login email doesn't exist. That way a
// wrong email takes as long as a wrong password, so response times don't
// reveal which emails have an account.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)

// SpendCheckTime runs one bcrypt comparison that always fails (see dummyHash).
func SpendCheckTime(password string) {
	_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
}

// PasswordProblem checks the length rules before hashing. It returns a message
// to show to the user, or "" when the password is fine.
func PasswordProblem(password string) string {
	if len(password) < MinPasswordLength {
		return "Password must be at least 8 characters"
	}
	if len(password) > MaxPasswordLength {
		return "Password must be at most 72 characters"
	}
	return ""
}
