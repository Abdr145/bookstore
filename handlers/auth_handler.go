package handlers

import (
	"bookstore/database"
	"bookstore/utils"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var u map[string]string
	c.BindJSON(&u)
	username := u["username"]
	password := u["password"]
	var id int
	err := database.DB.QueryRow(
		"INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id",
		username, password,
	).Scan(&id)

	if err != nil {
		c.JSON(400, gin.H{"error": "user exists"})
		return
	}

	c.JSON(200, gin.H{"message": "registered"})
}

func Login(c *gin.Context) {
	var u map[string]string
	c.BindJSON(&u)
	username := u["username"]
	password := u["password"]
	var id int
	var dbPass string

	err := database.DB.QueryRow(
		"SELECT id, password FROM users WHERE username=$1",
		username,
	).Scan(&id, &dbPass)

	if err != nil || dbPass != password {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	token, _ := utils.GenerateToken(id)

	c.JSON(200, gin.H{"token": token})
}
