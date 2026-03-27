package handlers

import (
	"net/http"
	"strconv"

	"bookstore/models"

	"github.com/gin-gonic/gin"
)

var books []models.Book
var bookID = 1

// GET /books (pagination + filter)
func GetBooks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	category := c.Query("category_id")

	var filtered []models.Book

	if category != "" {
		catID, _ := strconv.Atoi(category)
		for _, b := range books {
			if b.CategoryID == catID {
				filtered = append(filtered, b)
			}
		}
	} else {
		filtered = books
	}

	limit := 5
	start := (page - 1) * limit
	end := start + limit

	if start > len(filtered) {
		c.JSON(http.StatusOK, []models.Book{})
		return
	}

	if end > len(filtered) {
		end = len(filtered)
	}

	c.JSON(http.StatusOK, filtered[start:end])
}

// POST /books
func CreateBook(c *gin.Context) {
	var book models.Book

	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if book.Title == "" || book.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data"})
		return
	}

	book.ID = bookID
	bookID++

	books = append(books, book)
	c.JSON(http.StatusCreated, book)
}

// GET /books/:id
func GetBookByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for _, b := range books {
		if b.ID == id {
			c.JSON(http.StatusOK, b)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
}

// PUT /books/:id
func UpdateBook(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for i, b := range books {
		if b.ID == id {
			var updated models.Book

			if err := c.ShouldBindJSON(&updated); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			updated.ID = id
			books[i] = updated

			c.JSON(http.StatusOK, updated)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
}

// DELETE /books/:id
func DeleteBook(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	for i, b := range books {
		if b.ID == id {
			books = append(books[:i], books[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
}
