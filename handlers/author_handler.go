package handlers

import (
	"bookstore/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

var authors = make(map[int]models.Author)
var authorID = 1

func GetAuthors(c *gin.Context) {
	var list []models.Author
	for _, a := range authors {
		list = append(list, a)
	}
	c.JSON(http.StatusOK, list)
}

func CreateAuthor(c *gin.Context) {
	var a models.Author
	c.BindJSON(&a)
	a.ID = authorID
	authorID++
	authors[a.ID] = a
	c.JSON(http.StatusCreated, a)
}
