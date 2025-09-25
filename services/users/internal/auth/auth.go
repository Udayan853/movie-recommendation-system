package auth

import (
	"time"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
)

var (
	BearerTokenNotFoundErr error = errors.New("Bearer token not found")  
	APIKeyNotFoundErr error = errors.New("API Key not found")
)

func HashPasswordWithCost(password string, cost int) (string, error){
	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil{
		return "", err
	}
	return string(hash), nil 
}

func CheckPasswordHash(password, hash string) error{
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err
}

func MakeJWT(userID bson.ObjectID, tokenSecret string) (string, error){
	expiresIn, _ := time.ParseDuration("1h")
	claims := jwt.RegisteredClaims{
		Issuer: "users",
		IssuedAt: jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		Subject: userID.Hex(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)
	return token.SignedString([]byte(tokenSecret))
}
