package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	clams := jwt.RegisteredClaims{
		Issuer:    "chirpy-access",
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		Subject:   userID.String(),
	}
	tokem := jwt.NewWithClaims(jwt.SigningMethodHS256, clams)
	completed, err := tokem.SignedString([]byte(tokenSecret))
	if err != nil {
		fmt.Println("ERROR signing token")
		return "", err
	}
	return completed, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := &jwt.RegisteredClaims{}
	coin, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("ERROR: token signing method does not match")
		} else {
			return []byte(tokenSecret), nil
		}
	})
	if err != nil {
		fmt.Println("ERROR parsing token")
		return uuid.Nil, err
	}

	id_string, err := coin.Claims.GetSubject()
	if err != nil {
		fmt.Println("ERROR getting token subject")
		return uuid.Nil, err
	}
	user_id, err := uuid.Parse(id_string)
	if err != nil {
		fmt.Println("ERROR parsing id")
		return uuid.Nil, err
	}
	return user_id, nil
}
