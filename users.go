package main

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func getUsers(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(
			c.Request.Context(),
			`SELECT id,name,email,role,created_at FROM users ORDER BY id`,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		defer rows.Close()

		users := []User{}

		for rows.Next() {
			var u User

			if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			users = append(users, u)
		}

		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, users)
	}
}

func getMe(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("user_id")

		var u User

		err := db.QueryRow(
			c.Request.Context(),
			`SELECT id, name, email, role, created_at FROM users WHERE id = $1`,
			userID).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt)

		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "no user found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "unable to load user"})
			return
		}

		c.JSON(http.StatusOK, u)
	}
}

func updateUserRole(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		targetID, err := strconv.ParseInt(c.Param("id"), 10, 32)
		if err != nil || targetID < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid userid"})
			return
		}

		var input struct {
			Role string `json:"role" binding:"required,oneof=user admin"`
		}
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "choose between user or admin"})
			return
		}

		var u User
		err = db.QueryRow(
			c.Request.Context(),
			`UPDATE users SET role = $1 WHERE id = $2 RETURNING id, name, email, role, created_at`,
			input.Role, int32(targetID)).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt)

		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "no user found"})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "unable to update role"})
			return
		}

		c.JSON(http.StatusOK, u)
	}
}
