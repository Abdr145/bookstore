package handlers

import (
	"bookstore/database"
	"bookstore/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

var books = make(map[int]models.Book)
var nextID = 1

func GetBooks(c *gin.Context) {
	var list []models.Book

	for _, b := range books {
		list = append(list, b)
	}

	c.JSON(http.StatusOK, list)
}
func CreateBook(c *gin.Context) {
	var b models.Book

	if err := c.BindJSON(&b); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	b.ID = nextID
	nextID++

	books[b.ID] = b

	c.JSON(http.StatusCreated, b)
}

func GetBookByID(c *gin.Context) {
	id := c.Param("id")

	var b models.Book

	err := database.DB.QueryRow(
		"SELECT id, title, author_id, category_id, price FROM books WHERE id=$1",
		id,
	).Scan(&b.ID, &b.Title, &b.AuthorID, &b.CategoryID, &b.Price)

	if err != nil {
		c.JSON(404, gin.H{"error": "book not found"})
		return
	}

	c.JSON(200, b)
}

func UpdateBook(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	_, ok := books[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	var updated models.Book
	c.BindJSON(&updated)

	updated.ID = id
	books[id] = updated

	c.JSON(http.StatusOK, updated)
}
func DeleteBook(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)

	_, ok := books[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	delete(books, id)
	c.Status(http.StatusNoContent)
}
