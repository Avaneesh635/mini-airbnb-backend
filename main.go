package main

import "github.com/gin-gonic/gin"

func main() {
	db := connectDB()
	defer db.Close()

	createTables(db)
	r := gin.Default()
	r.POST("/users", createUser(db))

	r.Run(":8080")

}
