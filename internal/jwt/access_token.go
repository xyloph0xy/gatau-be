package jwt

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AccessTokenPayload struct {
	ID     string
	UserID string
}

func GenerateAccessToken(request AccessTokenPayload) (response TokenPayload, err error){
	expiredDuration, err := time.ParseDuration(os.Getenv("AUTH_ACCESS_TOKEN_EXPIRES"))

	if err != nil {
		return
	}

	expiresAt := time.Now().Add(expiredDuration)

	claims := &jwt.MapClaims{
		"jti": request.ID,
		"exp": expiresAt.Unix(),
		"uri": request.UserID,
	}

	token, err := GenerateJWT(claims, os.Getenv("AUTH_ACCESS_SECRET_KEY"))
	if err != nil {
		return
	}

	response = TokenPayload{
		Token:	token,
		ExpiresAt: expiresAt,
	}

	return
}