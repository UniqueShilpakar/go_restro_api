package utils

import (
	//"sync"
	//"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("Change-this-secret-key-before-production")//placeholder message,
func GenerateToken(userID int, email string, role string)(string, error){
	claims := jwt.MapClaims{
		"user_id": userID,
		"email":   email,
		"role":    role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

//validate token checks wheather the JWT Token is valid
func ValidateToken(tokenString string)(*jwt.Token, error){
	token, err := jwt.Parse(
		tokenString,
		func(token *jwt.Token) (interface{}, error){
			if token.Method != jwt.SigningMethodHS256{
				return nil, fmt.Errorf("Unexpected signing method")
			}
			return jwtSecret, nil 
		},
		jwt.WithValidMethods([] string{"HS256"}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return token, nil
}