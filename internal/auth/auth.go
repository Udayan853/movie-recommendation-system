package auth

import (
	"time"
	"errors"
	"strings"
	"net/http"
	"crypto/rand"
	"encoding/hex"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
)

var (
	BearerTokenNotFoundErr error = errors.New("Bearer token not found")  
	APIKeyNotFoundErr error = errors.New("API Key not found")
)

func ValidateJWT(tokenString, tokenSecret string) (string, error){
	claims := jwt.RegisteredClaims{}
	token, err := jwt.NewParser().ParseWithClaims(tokenString, &claims, func(token *jwt.Token)(any,error){
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok{
			return nil, errors.New("Unexpected Signing Method")
		}
		return []byte(tokenSecret), nil
	})

	if err != nil{
		return "", err
	}

	id, err := token.Claims.GetSubject()
	if err != nil{
		return "", err
	}
	return id, nil
}

func GetBearerToken(headers http.Header) (string, error){
	authHeaders, exists := headers["Authorization"]
	if !exists{
		return "", errors.New("Authorization Header does not exist");
	}

	token := ""
	for _, cur := range authHeaders{
		found, contains := strings.CutPrefix(cur, "Bearer ")
		if contains{
			token = found
			break
		}
	}
	if len(token) == 0{
		return "", BearerTokenNotFoundErr
	}

	return token, nil
}
