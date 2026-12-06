package auth

import (
	"errors"
	"im/cmd/Day13/internal/model"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const AccessTokenTTL = 15 * time.Minute

type AccessClaims struct {
	UserName  string `json:"username"`
	Role      string `json:"role"`
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func GenerateAccessToken(user model.User, secret []byte) (string, error) {
	if len(secret) < 32 {
		return "", errors.New("JWT 签名密钥至少需要 32 字节")
	}
	now := time.Now()
	claims := AccessClaims{
		UserName:  user.UserName,
		Role:      user.Role,
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "im",
			Subject:   strconv.FormatInt(user.ID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func ParseAccessToken(tokenString string, secret []byte) (*AccessClaims, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT 签名密钥至少需要 32 字节")
	}
	claims := &AccessClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(t *jwt.Token) (any, error) {
			return secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer("im"),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return nil, err
	}
	if token == nil || !token.Valid {
		return nil, errors.New("无效的token")
	}
	if claims.TokenType != "access" {
		return nil, errors.New("不是access Token")
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if userID <= 0 || err != nil {
		return nil, errors.New("Token 中的用户ID无效")
	}
	return claims, nil
}
