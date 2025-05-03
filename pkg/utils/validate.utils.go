package utils

import (
	"go-mvc/pkg/errs"
	"go-mvc/src/configs"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateJWT(mapClaims map[string]interface{}) (string, error) {
	claims := jwt.MapClaims{}

	for key, val := range mapClaims {
		claims[key] = val
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(configs.Cfgs.Key.HmacSecret))
}
func ParseJWT(tokenStr string) (map[string]interface{}, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errs.ErrJWTUnexpectedSign
		}
		return []byte(configs.Cfgs.Key.HmacSecret), nil
	})

	if err != nil || !token.Valid {
		return nil, errs.ErrJWTInvalidToken
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		return claims, nil
	}

	return nil, errs.ErrJWTInvalidCliams
}
