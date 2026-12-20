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

func GetAllFoods() ([]Food, error) {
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
    ORDER BY f.id
`

	rows, err := db.DBpool.Query(db.Ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var foods []Food

	for rows.Next() {
		var food Food
		err := rows.Scan(&food.ID, &food.Name, &food.Slug, &food.Description, &food.EstimatedPrice, &food.Currency, &food.CategoryID, &food.Category, &food.ImageURL)
		if err != nil {
			return nil, err
		}

		foods = append(foods, food)
	}

	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return foods, nil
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

func GetFoodCategories() ([]string, error) {
	query := `SELECT DISTINCT category FROM foods
	ORDER BY category`

	rows, err := db.DBpool.Query(db.Ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var categories []string

	for rows.Next() {
		var category string
		err = rows.Scan(&category)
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
