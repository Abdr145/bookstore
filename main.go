package main

import (
	"bookstore/database"
	"bookstore/handlers"
	"bookstore/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	database.InitDB()

	r := gin.Default()
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	protected := r.Group("/")
	protected.Use(utils.AuthMiddleware())

	protected.GET("/books", handlers.GetBooks)
	protected.POST("/books", handlers.CreateBook)
	protected.GET("/books/:id", handlers.GetBookByID)
	protected.PUT("/books/:id", handlers.UpdateBook)
	protected.DELETE("/books/:id", handlers.DeleteBook)

	protected.GET("/authors", handlers.GetAuthors)
	protected.POST("/authors", handlers.CreateAuthor)

	protected.GET("/categories", handlers.GetCategories)
	protected.POST("/categories", handlers.CreateCategory)

	protected.GET("/books/favorites", handlers.GetFavorites)
	protected.PUT("/books/:id/favorites", handlers.AddToFavorites)
	protected.DELETE("/books/:id/favorites", handlers.RemoveFromFavorites)

	r.Run(":8080")
}
