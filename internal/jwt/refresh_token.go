package jwt

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type RefreshTokenPayload struct {
	ID string
}

func GenereateRefreshToken(request RefreshTokenPayload) (response TokenPayload, err error) {
	expiredDuration, err := time.ParseDuration(os.Getenv("AUTH_REFRESH_TOKEN_EXPIRES"))
	if err != nil {
		return
	}

	expiresAt := time.Now().Add(expiredDuration)

	claims := &jwt.MapClaims{
		"jti": request.ID,
		"exp": expiresAt.Unix(),
	}

	token, err := GenerateJWT(claims, os.Getenv("AUTH_REFRESH_TOKEN_SECRET_KEY"))
	if err != nil {
		return
	}

	response = TokenPayload{
		Token: token,
		ExpiresAt: expiresAt,
	}

	return
}

func ClaimsRefreshToken(token string)(response RefreshTokenPayload, err error)  {
	claims, err := ClaimsJWT(token, os.Getenv("AUTH_REFRESH_TOKEN_SECRET_KEY"))
	if err != nil {
		return
	}

	response = RefreshTokenPayload{
		ID: claims["jti"].(string),
	}

	return
}
