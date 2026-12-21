package model

import (
	"chopwise/db"

	"github.com/google/uuid"
)

type Food struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Slug           string    `json:"slug"`
	Description    string    `json:"description"`
	EstimatedPrice *int64    `json:"estimated_price"`
	Currency       string    `json:"currency"`
	CategoryID     uuid.UUID `json:"category_id"`
	Category       string    `json:"category"`
	ImageURL       string    `json:"image_url"`
}

type Categories struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Slug string    `json:"slug"`
}

type FoodFilter struct {
	Search     *string
	CategoryID *uuid.UUID
	MinPrice   *int64
	MaxPrice   *int64
	SortBy     string
	Order      string
	Limit      int
	Offset     int
}

type Meta struct {
	Page      int
	Limit     int
	Total     int64
	TotalPage int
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
        f.image_url
    FROM foods f
    JOIN categories c ON f.category_id = c.id
	WHERE ($1::TEXT IS NULL OR f.name ILIKE '%'||$1|| '%')
	AND ($2::UUID IS NULL OR f.category_id=$2)
	AND ($3::BIGINT IS NULL OR f.estimated_price >= $3)
	AND ($4::BIGINT IS NULL OR f.estimated_price <= $4)
	ORDER BY
		CASE WHEN $5 = 'price' AND $6 = 'asc' THEN f.estimated_price END ASC,
		CASE WHEN $5 = 'price' AND $6 = 'desc' THEN f.estimated_price END DESC,
		CASE WHEN $5 = 'name' AND $6 = 'asc' THEN f.name END ASC,
		CASE WHEN $5 = 'name' AND $6 = 'desc' THEN f.name END DESC,
    f.id ASC
    LIMIT $7
    OFFSET $8;
`

	countQuery := `
	SELECT COUNT(*)
    FROM foods f
	WHERE ($1::TEXT IS NULL OR f.name ILIKE '%'||$1|| '%')
	AND ($2::UUID IS NULL OR f.category_id=$2)
	AND ($3::BIGINT IS NULL OR f.estimated_price >= $3)
	AND ($4::BIGINT IS NULL OR f.estimated_price <= $4);`

	rows, err := db.DBpool.Query(db.Ctx, query, foodFiter.Search, foodFiter.CategoryID, foodFiter.MinPrice, foodFiter.MaxPrice, foodFiter.SortBy, foodFiter.Order, foodFiter.Limit, foodFiter.Offset)

	if err != nil {
		return nil, 0, err
	}

	defer rows.Close()

	var foods []Food

	for rows.Next() {
		var food Food
		err := rows.Scan(&food.ID, &food.Name, &food.Slug, &food.Description, &food.EstimatedPrice, &food.Currency, &food.CategoryID, &food.Category, &food.ImageURL)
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
	).Scan(&total)

	return foods, total, nil
}

func GetFoodById(id uuid.UUID) (*Food, error) {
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
        f.image_url
    FROM foods f
    JOIN categories c ON f.category_id = c.id
    WHERE f.id = $1
`

	row := db.DBpool.QueryRow(db.Ctx, query, id)

	var food Food

	err := row.Scan(&food.ID, &food.Name, &food.Slug, &food.Description, &food.EstimatedPrice, &food.Currency, &food.CategoryID, &food.Category, &food.ImageURL)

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
