package jwt

import (
	"errors"
	"time"
	"web_template/internal/config"

	"github.com/golang-jwt/jwt/v4"
)

// const TokenExpireDuration = time.Hour * 2

var mySecret = []byte("wjk")

// MyClaims 自定义声明结构体并内嵌 jwt.StandardClaims
type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

// GenerateToken 生成token
func GenerateToken(userID int64) (string, error) {

	expireTime := time.Now().Add(time.Duration(config.Conf.JWTConfig.Expire) * time.Hour)
	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    config.Conf.JWTConfig.Issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.Conf.JWTConfig.Secret))

}

// ParseToken 解析JWT
func ParseToken(tokenStr string) (*Claims, error) {

	claims := new(Claims)
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(config.Conf.JWTConfig.Secret), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil

}
