package handlers

import (
	"net/http"

	"bookstore/models"

	"github.com/gin-gonic/gin"
)

var authors []models.Author
var authorID = 1

func GetAuthors(c *gin.Context) {
	c.JSON(http.StatusOK, authors)
}

func CreateAuthor(c *gin.Context) {
	var a models.Author

	if err := c.ShouldBindJSON(&a); err != nil || a.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid"})
		return
	}

	a.ID = authorID
	authorID++

	authors = append(authors, a)
	c.JSON(http.StatusCreated, a)
}
