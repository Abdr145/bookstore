package handlers

import (
	"bookstore/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

var categories = make(map[int]models.Category)
var categoryID = 1

func GetCategories(c *gin.Context) {
	var list []models.Category
	for _, c := range categories {
		list = append(list, c)
	}
	c.JSON(http.StatusOK, list)
}
func CreateCategory(c *gin.Context) {
	var cat models.Category
	c.BindJSON(&cat)
	cat.ID = categoryID
	categoryID++
	categories[cat.ID] = cat
	c.JSON(http.StatusCreated, cat)
}
