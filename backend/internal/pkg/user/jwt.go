package user

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/jeyem/passwd"
	"gitlab.com/MahdiRazaqi/iran-dar-gozar-tarikh/config"
	"go.mongodb.org/mongo-driver/bson"
)

const expireDuration = time.Hour * 168

// JwtClaims jwt token
type JwtClaims struct {
	Email string `json:"email"`
	jwt.StandardClaims
}

// CreateToken creating token
func (u *User) CreateToken() (string, error) {
	claims := new(JwtClaims)
	claims.Email = u.Email
	claims.ExpiresAt = time.Now().Add(expireDuration).Unix()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.C.SecretKey))
}

// GetToken get user token
func GetToken(req *http.Request) string {
	cleared := strings.Replace(req.Header.Get("Authorization"), " ", "", -1)
	return strings.Replace(cleared, "Bearer", "", -1)
}

// LoadByEmail load by email number
func LoadByEmail(email string) (*User, error) {
	return FindOne(bson.M{"email": strings.ToLower(email)})
}

// LoadByToken loading user from token
func LoadByToken(tokenStr string) (*User, error) {
	if tokenStr == "" {
		return nil, errors.New("token is empty")
	}

	token, _ := jwt.ParseWithClaims(tokenStr, &JwtClaims{}, func(token *jwt.Token) (interface{}, error) {
		claims := token.Claims.(*JwtClaims)
		return claims, nil
	})

	claims, ok := token.Claims.(*JwtClaims)
	if !ok {
		return nil, errors.New("converting token failed")
	}

	return LoadByEmail(claims.Email)
}

// AuthByEmail authenticate with email
func AuthByEmail(email, password string) (*User, error) {
	autherr := errors.New("email or password not matched")

	u, err := LoadByEmail(email)
	if err != nil {
		return nil, autherr
	}

	if ok := passwd.Check(password, u.Password); !ok {
		return nil, autherr
	}

	return u, nil
}
