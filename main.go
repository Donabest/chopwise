package main

import (
	"chopwise/db"
	"chopwise/model"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func main() {
	db.DBInit()
	server := gin.Default()

	server.GET("/healthy", healthHandler)
	server.GET("/foods", getAllFoods)
	server.GET("/foods/:id", getFood)
	server.GET("/foods/category", getFoodCategories)
	server.Run(":8080")
}

func healthHandler(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{"message": "Chopwise API is running"})
}

func getAllFoods(context *gin.Context) {
	foods, err := model.GetAllFoods()

	if err != nil {
		log.Println("GetAllFoods error:", err)

		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch foods. Please try again later"})

		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "successfully", "data": foods})
}

func getFood(context *gin.Context) {
	foodId, err := uuid.Parse(context.Param("id"))

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid food ID"})
		return
	}

	food, err := model.GetFoodById(foodId)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			context.JSON(http.StatusNotFound, gin.H{
				"message": "Food not found",
			})
			return
		}

		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not get requested food",
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "successfully", "data": food})

}

func getFoodCategories(context *gin.Context) {
	categories, err := model.GetFoodCategories()

	if err != nil {
		log.Println("categories error:", err)

		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch categories. Please try again later"})

		return
	}

	context.JSON(http.StatusOK, gin.H{"message": "Categories retrieved successfully", "data": categories})
}
