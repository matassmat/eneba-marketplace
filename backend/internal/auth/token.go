package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TokenTTL is how long a login token is valid.
const TokenTTL = 7 * 24 * time.Hour

// Claims is what we put inside the token. RegisteredClaims gives the standard
// fields: sub (subject = user id), iat (issued at) and exp (expires at).
type Claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

// NewToken creates a signed JWT for a user. HS256 = HMAC-SHA256 with our secret:
// anyone can READ the token (it's only base64), but nobody can CHANGE it
// (e.g. put another user id inside) without the secret, because the signature
// would no longer match.
func NewToken(secret []byte, userID int64, email string) (string, error) {
	now := time.Now()
	claims := Claims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

// ParseToken checks a token and returns the user id inside it.
// It fails if the signature is wrong, the token expired, or the token claims
// any algorithm other than HS256 (WithValidMethods blocks the classic
// "alg: none" trick, where a token says it needs no signature at all).
func ParseToken(secret []byte, tokenString string) (int64, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenString, claims,
		func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return 0, errors.New("token has no valid user id")
	}
	return userID, nil
}
