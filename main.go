package main

import (
	"chopwise/db"
	"chopwise/model"
	"errors"
	"log"
	"math"
	"net/http"
	"strconv"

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
	var searchFilter *string
	search := context.Query("search")

	if search != "" {
		searchFilter = &search
	}

	var categoryID *uuid.UUID
	categoryValue := context.Query("categoryId")

	if categoryValue != "" {
		parsedCategoryID, err := uuid.Parse(categoryValue)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid category ID"})
			return
		}
		categoryID = &parsedCategoryID
	}

	var MinPrice *int64
	MinPriceValue := context.Query("min_price")

	if MinPriceValue != "" {
		parsedMinPrice, err := strconv.ParseInt(MinPriceValue, 10, 64)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse minPrice value"})
			return
		}

		MinPrice = &parsedMinPrice
	}

	var MaxPrice *int64
	MaxPriceValue := context.Query("max_price")

	if MaxPriceValue != "" {
		parsedMaxPrice, err := strconv.ParseInt(MaxPriceValue, 10, 64)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse maxPrice value"})
			return
		}

		MaxPrice = &parsedMaxPrice
	}

	var cuisine *string
	cuisineValue := context.Query("cuisine")

	if cuisineValue != "" {
		cuisine = &cuisineValue
	}

	var foodType *string
	foodTypeValue := context.Query("food_type")

	if foodTypeValue != "" {
		foodType = &foodTypeValue
	}

	var mealTypesID *uuid.UUID
	mealTypesValue := context.Query("meal_type_id")

	if mealTypesValue != "" {
		parsedValue, err := uuid.Parse(mealTypesValue)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"message": "Invalid Meal type ID"})
			return
		}
		mealTypesID = &parsedValue
	}

	sortBy := context.DefaultQuery("sort_by", "name")
	order := context.DefaultQuery("order", "asc")
	limit := context.DefaultQuery("limit", "10")
	page := context.DefaultQuery("page", "1")

	limitValue, err := strconv.Atoi(limit)

	if err != nil || limitValue < 1 || limitValue > 100 {
		context.JSON(400, gin.H{"message": "Invalid limit"})
		return
	}

	pageValue, err := strconv.Atoi(page)
	if err != nil || pageValue < 1 {
		context.JSON(400, gin.H{"message": "Invalid page"})
		return
	}
	if sortBy != "price" && sortBy != "name" {
		context.JSON(400, gin.H{"message": "Invalid sort_by"})
		return
	}

	if order != "asc" && order != "desc" {
		context.JSON(400, gin.H{"message": "Invalid order"})
		return
	}

	offset := (pageValue - 1) * limitValue

	foods, total, err := model.GetAllFoods(model.FoodFilter{
		Search:      searchFilter,
		CategoryID:  categoryID,
		MinPrice:    MinPrice,
		MaxPrice:    MaxPrice,
		Cuisine:     cuisine,
		FoodType:    foodType,
		MealTypesId: mealTypesID,
		SortBy:      sortBy,
		Order:       order,
		Limit:       limitValue,
		Offset:      offset,
	})

	if err != nil {
		log.Println("GetAllFoods error:", err)

		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch foods. Please try again later"})

		return
	}

	totalPages := int(math.Ceil(float64(total) / float64(limitValue)))

	meta := model.Meta{
		Page:      pageValue,
		Limit:     limitValue,
		Total:     total,
		TotalPage: max(1, totalPages),
	}

	context.JSON(http.StatusOK, gin.H{"message": "successfully", "length": meta.Total, "data": foods, "meta": meta})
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
