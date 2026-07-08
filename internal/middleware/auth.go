package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Auth valida o JWT do header "Authorization: Bearer <token>" (HS256) e coloca
// o subject no contexto. Aplique nos grupos de rotas que exigem autenticação:
//
//	protected := v1.Group("", middleware.Auth(cfg.JWTSecret))
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		tokenString, found := strings.CutPrefix(header, "Bearer ")
		if !found {
			unauthorized(c, "token ausente")
			return
		}

		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
			return []byte(secret), nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
		if err != nil || !token.Valid {
			unauthorized(c, "token inválido ou expirado")
			return
		}

		if sub, err := token.Claims.GetSubject(); err == nil {
			c.Set("userID", sub)
		}
		c.Next()
	}
}

// GenerateToken emite um JWT HS256 — útil para o endpoint de login.
func GenerateToken(secret, subject string, ttl time.Duration) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   subject,
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func unauthorized(c *gin.Context, message string) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"status":    http.StatusUnauthorized,
		"error":     "UNAUTHORIZED",
		"message":   message,
		"timestamp": time.Now().UTC(),
	})
}
