package utils

import (
	"errors"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
)

type JWTClaims struct {
	UserID string   `json:"user_id"`
	Name  string `json:"name"`
	Username  string `json:"username"`
	ProfilePictureURL  string `json:"profile_picture_url"`
	BannerURL  string `json:"banner_url"`
	Email  string `json:"email"`
	IsAdmin  bool `json:"is_admin"`
	jwt.RegisteredClaims
}

type JWTUtil struct {
	accessSecret  string
	refreshSecret string
	issuer        string
	accessExpiry  time.Duration
	refreshExpiry time.Duration
}

func NewJWTUtil(accessSecret, refreshSecret, issuer string, accessExpiry, refreshExpiry time.Duration) *JWTUtil {
	return &JWTUtil{
		accessSecret:  accessSecret,
		refreshSecret: refreshSecret,
		issuer:        issuer,
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
	}
}

func (j *JWTUtil) GenerateTokens(user models.User) (accessToken string, refreshToken string, err error) {
	accessClaims := JWTClaims{
		UserID: user.ID,
		Name:  user.Name,
		Username:  user.Username,
		ProfilePictureURL:  user.ProfilePictureURL,
		BannerURL:  user.BannerURL,
		Email:  user.Email,
		IsAdmin:  user.IsAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.accessExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    j.issuer,
		},
	}
	
	refreshClaims := JWTClaims{
		UserID: user.ID,
		Name:  user.Name,
		Username:  user.Username,
		ProfilePictureURL:  user.ProfilePictureURL,
		BannerURL:  user.BannerURL,
		Email:  user.Email,
		IsAdmin: user.IsAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.refreshExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    j.issuer,
		},
	}
	
	accessTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err = accessTokenObj.SignedString([]byte(j.accessSecret))
	if err != nil {
		return "", "", err
	}
	
	refreshTokenObj := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err = refreshTokenObj.SignedString([]byte(j.refreshSecret))
	if err != nil {
		return "", "", err
	}
	
	return accessToken, refreshToken, nil
}

func (j *JWTUtil) ValidateAccessToken(tokenString string) (*JWTClaims, error) {
	return j.validateToken(tokenString, j.accessSecret)
}

func (j *JWTUtil) ValidateRefreshToken(tokenString string) (*JWTClaims, error) {
	return j.validateToken(tokenString, j.refreshSecret)
}

func (j *JWTUtil) validateToken(tokenString string, secretKey string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(secretKey), nil
	})
	
	if err != nil {
		return nil, err
	}
	
	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}
	
	return nil, ErrInvalidToken
}
