package main

import (
	"errors"
	"math"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gin-gonic/gin"
)

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		header := c.GetHeader("Authorization")

		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing or invalid token"})
			return
		}

		tokenStr := strings.TrimPrefix(header, "Bearer ")

		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "authentication unavailable"})
			return
		}

		token, err := jwt.Parse(
			tokenStr,
			func(_ *jwt.Token) (any, error) {
				return []byte(secret), nil
			},
			jwt.WithValidMethods([]string{"HS256"}),
			jwt.WithExpirationRequired(),
		)

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid or expired token"})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token claims"})
			return
		}

		userID, idOK := claims["user_id"].(float64)
		role, roleOK := claims["role"].(string)

		if !idOK || userID < 1 || userID > math.MaxInt32 || userID != float64(int(userID)) ||
			!roleOK || role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token claims"})
			return
		}

		c.Set("user_id", int(userID))
		c.Set("role", role)
		c.Next()
	}
}

func requiresRole(db *pgxpool.Pool, requireRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		callerID := c.GetInt("user_id")

		var role string

		err := db.QueryRow(
			c.Request.Context(),
			`SELECT role FROM users WHERE id = $1`, callerID).Scan(&role)

		if errors.Is(err, pgx.ErrNoRows) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permision"})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "unable to check permission"})
			return
		}

		if role != requireRole {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "insufficient permision"})
			return
		}

		c.Next()

	}
}
