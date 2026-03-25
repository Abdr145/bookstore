package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
)

var authors []models.Author
var nextAuthorID = 1

func GetAuthors(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(authors)
}

func CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var author models.Author
	json.NewDecoder(r.Body).Decode(&author)

	if author.Name == "" {
		http.Error(w, "Invalid data", http.StatusBadRequest)
		return
	}
	author.ID = nextAuthorID
	nextAuthorID++
	authors = append(authors, author)

	json.NewEncoder(w).Encode(author)
}
