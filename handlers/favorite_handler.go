package handlers

import (
	"bookstore/database"
	"bookstore/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func AddToFavorites(c *gin.Context) {
	userID := utils.GetUserID(c)
	bookID, _ := strconv.Atoi(c.Param("id"))
	_, err := database.DB.Exec(
		"INSERT INTO favorite_books (user_id, book_id) VALUES ($1, $2) ON CONFLICT DO NOTHING",
		userID, bookID,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "added"})
}

func RemoveFromFavorites(c *gin.Context) {
	userID := utils.GetUserID(c)
	bookID, _ := strconv.Atoi(c.Param("id"))
	_, err := database.DB.Exec(
		"DELETE FROM favorite_books WHERE user_id=$1 AND book_id=$2",
		userID, bookID,
	)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "removed"})
}

func GetFavorites(c *gin.Context) {
	userID := utils.GetUserID(c)
	rows, err := database.DB.Query(
		"SELECT book_id FROM favorite_books WHERE user_id=$1",
		userID,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	var books []int
	for rows.Next() {
		var id int
		rows.Scan(&id)
		books = append(books, id)
	}
	c.JSON(http.StatusOK, books)
}
