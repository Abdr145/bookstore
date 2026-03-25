package handlers

import (
	"bookstore/models"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

var books []models.Book
var nextBookID = 1

func GetBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	limit, _ := strconv.Atoi(query.Get("limit"))

	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 5
	}

	start := (page - 1) * limit
	end := start + limit

	if start > len(books) {
		start = len(books)
	}
	if end > len(books) {
		end = len(books)
	}

	json.NewEncoder(w).Encode(books[start:end])
}
func GetBookByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, _ := strconv.Atoi(idStr)

	for _, b := range books {
		if b.ID == id {
			json.NewEncoder(w).Encode(b)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}
func CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	json.NewDecoder(r.Body).Decode(&book)

	if book.Title == "" || book.Price < 0 {
		http.Error(w, "Invalid data", http.StatusBadRequest)
		return
	}

	book.ID = nextBookID
	nextBookID++
	books = append(books, book)
	json.NewEncoder(w).Encode(book)
}
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, _ := strconv.Atoi(idStr)

	for i, b := range books {
		if b.ID == id {
			var updated models.Book
			json.NewDecoder(r.Body).Decode(&updated)

			if updated.Title == "" || updated.Price < 0 {
				http.Error(w, "Invalid data", http.StatusBadRequest)
				return
			}

			updated.ID = id
			books[i] = updated

			json.NewEncoder(w).Encode(updated)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, _ := strconv.Atoi(idStr)

	for i, b := range books {
		if b.ID == id {
			books = append(books[:i], books[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}
