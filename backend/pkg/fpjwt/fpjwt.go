package fpjwt

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
)

const subject = "FORGET_PASSWORD_SUBJECT"

// CreateToken create forget password token
func CreateToken(secretKey, id string) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)

	claims := token.Claims.(jwt.MapClaims)
	claims["jti"] = id
	claims["sub"] = subject
	claims["exp"] = time.Now().Add(time.Hour).Unix()

	t, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}

	return t, nil
}

// LoadToken load token from token string
func LoadToken(secretKey, tokenString string) (*jwt.Token, error) {
	if tokenString == "" {
		return nil, errors.New("token is empty")
	}

	token, _ := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("converting token failed")
	}

	if claims["sub"] != subject {
		return nil, errors.New("token subject not valid")
	}

	return token, nil
}

// GetID get id from token model
func GetID(secretKey, tokenString string) (string, error) {
	token, err := LoadToken(secretKey, tokenString)
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New("converting token failed")
	}

	return claims["jti"].(string), nil
}

// IsValid is valid token string
func IsValid(secretKey, tokenString string) bool {
	token, err := LoadToken(secretKey, tokenString)
	if err != nil {
		return false
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}

	return claims["sub"] == subject
}

// GetTokenFromRequest get token string from request
func GetTokenFromRequest(req *http.Request) string {
	cleared := strings.Replace(req.Header.Get("Authorization"), " ", "", -1)
	return strings.Replace(cleared, "Bearer", "", -1)
}

// IsValidFromRequest is valid forget password jwt from request
func IsValidFromRequest(secretKey string, req *http.Request) bool {
	tokenString := GetTokenFromRequest(req)

	return IsValid(secretKey, tokenString)
}
