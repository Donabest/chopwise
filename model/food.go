package model

import (
	"chopwise/db"
	"encoding/json"

	"github.com/google/uuid"
)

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

type Categories struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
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

func GetAllFoods(foodFiter FoodFilter) ([]Food, int64, error) {
	query := `
    SELECT
        f.id,
        f.name,
        f.slug,
        f.description,
        f.estimated_price,
        f.currency,
        f.category_id,
        c.name AS category,
        f.image_url,
		f.food_type,
        f.cuisine,
        f.serving_size,
        f.prep_time_minutes
    FROM foods f
    JOIN categories c ON f.category_id = c.id
	WHERE ($1::TEXT IS NULL OR f.name ILIKE '%'||$1|| '%')
	AND ($2::UUID IS NULL OR f.category_id=$2)
	AND ($3::BIGINT IS NULL OR f.estimated_price >= $3)
	AND ($4::BIGINT IS NULL OR f.estimated_price <= $4)
	AND ($5::TEXT IS NULL OR f.cuisine=$5)
	AND ($6::TEXT IS NULL OR f.food_type=$6)
	AND (
    $7::UUID IS NULL
    OR EXISTS (
        SELECT 1
        FROM food_meal_types fmt
        WHERE fmt.food_id = f.id
        AND fmt.meal_type_id = $7
      )
    )
	ORDER BY
		CASE WHEN $8 = 'price' AND $9 = 'asc' THEN f.estimated_price END ASC,
		CASE WHEN $8 = 'price' AND $9 = 'desc' THEN f.estimated_price END DESC,
		CASE WHEN $8 = 'name' AND $9 = 'asc' THEN f.name END ASC,
		CASE WHEN $8 = 'name' AND $9 = 'desc' THEN f.name END DESC,
    f.id ASC
    LIMIT $10
    OFFSET $11;
`

	countQuery := `
	SELECT COUNT(*)
    FROM foods f
	WHERE ($1::TEXT IS NULL OR f.name ILIKE '%'||$1|| '%')
	AND ($2::UUID IS NULL OR f.category_id=$2)
	AND ($3::BIGINT IS NULL OR f.estimated_price >= $3)
	AND ($4::BIGINT IS NULL OR f.estimated_price <= $4)
	AND ($5::TEXT IS NULL OR f.cuisine=$5)
	AND ($6::TEXT IS NULL OR f.food_type=$6)
	AND (
    $7::UUID IS NULL
    OR EXISTS (
        SELECT 1
        FROM food_meal_types fmt
        WHERE fmt.food_id = f.id
        AND fmt.meal_type_id = $7
      )
    );`

	rows, err := db.DBpool.Query(db.Ctx, query, foodFiter.Search, foodFiter.CategoryID, foodFiter.MinPrice, foodFiter.MaxPrice, foodFiter.Cuisine, foodFiter.FoodType, foodFiter.MealTypesId, foodFiter.SortBy, foodFiter.Order, foodFiter.Limit, foodFiter.Offset)

	if err != nil {
		return nil, 0, err
	}

	defer rows.Close()

	var foods []Food

	for rows.Next() {
		var food Food
		err := rows.Scan(&food.ID, &food.Name, &food.Slug, &food.Description, &food.EstimatedPrice, &food.Currency, &food.CategoryID, &food.Category, &food.ImageURL, &food.FoodType, &food.Cuisine, &food.ServingSize, &food.PrepTimeMinutes)
		if err != nil {
			return nil, 0, err
		}

		foods = append(foods, food)
	}

	err = rows.Err()

	if err != nil {
		return nil, 0, err
	}

	var total int64

	err = db.DBpool.QueryRow(
		db.Ctx,
		countQuery,
		foodFiter.Search,
		foodFiter.CategoryID,
		foodFiter.MinPrice,
		foodFiter.MaxPrice,
		foodFiter.Cuisine,
		foodFiter.FoodType,
		foodFiter.MealTypesId,
	).Scan(&total)

	if err != nil {
		return nil, 0, err
	}

	return foods, total, nil
}

func GetFoodById(id uuid.UUID) (*FoodDetailsResponse, error) {
	query := `
    SELECT
        f.id,
        f.name,
        f.slug,
        f.description,
        f.estimated_price,
        f.currency,
        f.category_id,
        c.name AS category,
        f.image_url,
		f.food_type,
        f.cuisine,
        f.serving_size,
        f.prep_time_minutes,
    COALESCE(
		JSON_AGG(
			JSON_BUILD_OBJECT(
				'id', i.id,
				'name', i.name,
				'quantity', fi.quantity,
				'unit', fi.unit
			)
		) FILTER (WHERE i.id IS NOT NULL),
		'[]'::JSON
	) AS ingredients,
	COALESCE(
    (
        SELECT JSON_AGG(mt.name)
        FROM food_meal_types fmt
        JOIN meal_types mt ON fmt.meal_type_id = mt.id
        WHERE fmt.food_id = f.id
    ),
    '[]'::JSON
	) AS meal_types
    FROM foods f
    JOIN categories c ON f.category_id = c.id
	LEFT JOIN food_ingredients fi ON f.id = fi.food_id
	LEFT JOIN ingredients i ON fi.ingredient_id = i.id
    WHERE f.id = $1
	GROUP BY f.id, c.id
`

	row := db.DBpool.QueryRow(db.Ctx, query, id)

	var food FoodDetailsResponse
	var ingredientsJSON []byte
	var mealTypeJson []byte

	err := row.Scan(&food.ID, &food.Name, &food.Slug, &food.Description, &food.EstimatedPrice, &food.Currency, &food.CategoryID, &food.Category, &food.ImageURL, &food.FoodType, &food.Cuisine, &food.ServingSize, &food.PrepTimeMinutes, &ingredientsJSON, &mealTypeJson)

	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(ingredientsJSON, &food.Ingredients)

	if err != nil {
		return nil, err
	}

	err = json.Unmarshal(mealTypeJson, &food.MealTypes)

	if err != nil {
		return nil, err
	}

	return &food, err
}

func GetFoodCategories() ([]Categories, error) {
	query := `SELECT id, name, slug FROM categories`

	rows, err := db.DBpool.Query(db.Ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var categories []Categories

	for rows.Next() {
		var category Categories
		err = rows.Scan(&category.ID, &category.Name, &category.Slug)
		if err != nil {
			return nil, err
		}

		categories = append(categories, category)
	}

	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return categories, nil
}
