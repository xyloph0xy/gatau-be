package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/pkg/errors"
	"github.com/xyloph0xy/gatau-be/internal/constant"
)

type TokenPayload struct {
	Token	string
	ExpiresAt	time.Time
}

func GenerateJWT(claims jwt.Claims, secretKey string) (token string, err error) {
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token, err = jwtToken.SignedString([]byte(secretKey))

	return
}

func ClaimsJWT(token, secretKey string) (claims jwt.MapClaims, err error) {
	jwtToken, err := jwt.ParseWithClaims(token, &claims,
		func(token *jwt.Token) (interface{}, error) {
			if jwt.GetSigningMethod("HS256") != token.Method {
				return nil, errors.Wrapf(err, "Unexpected signing method: %v", token.Header["alg"])
			}

			return []byte(secretKey), nil
		},
	)

	if err != nil {
		return
	}

	if jwtToken == nil || !jwtToken.Valid {
		err = errors.Wrap(constant.ErrTokenInvalid, "jwt token is nil or invalid")
		return
	}

	return
}
