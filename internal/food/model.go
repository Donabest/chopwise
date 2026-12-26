package food

import "github.com/google/uuid"

type Food struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Slug            string    `json:"slug"`
	Description     string    `json:"description"`
	EstimatedPrice  *int64    `json:"estimated_price"`
	Currency        string    `json:"currency"`
	CategoryID      uuid.UUID `json:"category_id"`
	Category        string    `json:"category"`
	ImageURL        string    `json:"image_url"`
	FoodType        *string   `json:"food_type"`
	Cuisine         *string   `json:"cuisine"`
	ServingSize     *string   `json:"serving_size"`
	PrepTimeMinutes *int      `json:"prep_time_minutes"`
}

type FoodDetailsResponse struct {
	Food
	Ingredients []FoodIngredient `json:"ingredients"`
	MealTypes   []string         `json:"meal_types"`
}

type FoodFilter struct {
	Search      *string
	CategoryID  *uuid.UUID
	MinPrice    *int64
	MaxPrice    *int64
	Cuisine     *string
	FoodType    *string
	MealTypesId *uuid.UUID
	SortBy      string
	Order       string
	Limit       int
	Offset      int
}

type Meta struct {
	Page      int
	Limit     int
	Total     int64
	TotalPage int
}

type FoodIngredient struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Quantity *float64  `json:"quantity"`
	Unit     *string   `json:"unit"`
}

type MealTypes struct {
	ID   uuid.UUID
	Name string
}
