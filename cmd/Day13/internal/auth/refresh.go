package auth

import (
	"crypto/rand"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const RefreshTokenTTL = 7 * 24 * time.Hour

type RefreshClaims struct {
	TokenType string `json:"token_type"`
	jwt.RegisteredClaims
}

func GenerateRefreshToken(userID int64, secret []byte) (string, *RefreshClaims, error) {
	if len(secret) < 32 {
		return "", nil, errors.New("JWT 签名的密钥必须大于等于32字节")
	}
	if userID <= 0 {
		return "", nil, errors.New("用户 ID 无效")
	}
	now := time.Now()
	claims := &RefreshClaims{
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "im",
			Subject:   strconv.FormatInt(userID, 10),
			ID:        rand.Text(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(RefreshTokenTTL)),
		},
	}
	tokenString, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if err != nil {
		return "", nil, err
	}
	return tokenString, claims, nil
}

func ParseRefreshToken(tokenString string, secret []byte) (*RefreshClaims, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT 签名的密钥必须大于等于32字节")
	}
	claims := &RefreshClaims{}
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
		return nil, errors.New("无效的 Refresh Token")
	}

	if claims.TokenType != "refresh" {
		return nil, errors.New("不是 Refresh Token")
	}
	if claims.ID == "" {
		return nil, errors.New("Refresh Token 缺少凭证编号")
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID <= 0 {
		return nil, errors.New("Refresh Token 中的用户 ID 无效")
	}

	return claims, nil

}
