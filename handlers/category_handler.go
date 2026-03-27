package handlers

import (
	"net/http"

	"bookstore/models"

	"github.com/gin-gonic/gin"
)

var categories []models.Category
var categoryID = 1

func GetCategories(c *gin.Context) {
	c.JSON(http.StatusOK, categories)
}

func CreateCategory(c *gin.Context) {
	var ctg models.Category

	if err := c.ShouldBindJSON(&ctg); err != nil || ctg.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid"})
		return
	}

	ctg.ID = categoryID
	categoryID++

	categories = append(categories, ctg)
	c.JSON(http.StatusCreated, ctg)
}
