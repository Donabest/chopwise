package mealtype

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetMealTypes(context *gin.Context) {
	mealTypes, err := fetchMealTypes()

	if err != nil {
		log.Println("mealType error:", err)

		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch meal types. Please try again later"})

		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Meal types retrieved successfully", "data": mealTypes})
}
