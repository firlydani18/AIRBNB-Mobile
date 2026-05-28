package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthClaims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// GenerateToken membuat JWT access/refresh berdasarkan secret terkait.
func GenerateToken(cfg config.Config, userID uint, role string, ttl time.Duration, refresh bool) (string, error) {
	secret := cfg.JWTSecret
	if refresh {
		secret = cfg.JWTRefreshSecret
	}
	claims := AuthClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    cfg.JWTIssuer,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// ParseToken memverifikasi JWT dan mengembalikan claims.
func ParseToken(cfg config.Config, tokenStr string, refresh bool) (*AuthClaims, error) {
	secret := cfg.JWTSecret
	if refresh {
		secret = cfg.JWTRefreshSecret
	}
	token, err := jwt.ParseWithClaims(tokenStr, &AuthClaims{}, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*AuthClaims)
	if !ok || !token.Valid {
		return nil, jwt.ErrTokenInvalidClaims
	}
	return claims, nil
}

// RequireAuth middleware validasi bearer token dan inject claims ke context.
func RequireAuth(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "missing bearer token"})
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := ParseToken(cfg, tokenStr, false)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": "invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// RequireRoles middleware otorisasi berdasarkan role yang diizinkan.
func RequireRoles(roles ...string) gin.HandlerFunc {
	roleMap := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		roleMap[r] = struct{}{}
	}

	return func(c *gin.Context) {
		role, _ := c.Get("role")
		roleStr, _ := role.(string)
		if _, ok := roleMap[roleStr]; !ok {
			c.JSON(http.StatusForbidden, gin.H{"success": false, "error": "forbidden"})
			c.Abort()
			return
		}
		c.Next()
	}
}
