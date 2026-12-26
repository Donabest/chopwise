package category

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetFoodCategories(context *gin.Context) {
	categories, err := fetchFoodCategories()

	if err != nil {
		log.Println("categories error:", err)

		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch categories. Please try again later"})

		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Categories retrieved successfully", "data": categories})
}
