package routes

import (
	"chopwise/internal/category"
	"chopwise/internal/food"
	"chopwise/internal/mealtype"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RegisteredRoutes(server *gin.Engine) {
	server.GET("/healthy", func(context *gin.Context) {
		context.JSON(http.StatusOK, gin.H{"message": "Chopwise API is running"})
	})
	server.GET("/foods", food.GetAllFoods)
	server.GET("/foods/:id", food.GetFoodById)
	server.GET("/category", category.GetFoodCategories)
	server.GET("/foods/:id/related", food.GetRelatedFoods)
	server.GET("/meal-types", mealtype.GetMealTypes)
}
