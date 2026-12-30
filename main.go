package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	db := connectDB()
	defer db.Close()

	redisClient, err := connectRedis()
	if err != nil {
		log.Fatal(err)
	}
	defer redisClient.Close()
	log.Println("connected to Redis")

	createTables(db)

	r := gin.Default()
	r.POST("/auth/register", register(db))
	r.POST("/auth/login", login(db))
	r.GET("/users", authMiddleware(), requireRole(db, "admin"), getUsers(db))
	r.GET("/me", authMiddleware(), getMe(db))
	r.PATCH("/users/:id/role", authMiddleware(), requireRole(db, "admin"), updateUserRole(db))

	r.Run(":8080")
}
