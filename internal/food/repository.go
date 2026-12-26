package food

import (
	"chopwise/db"
	"encoding/json"

	"github.com/google/uuid"
)

func fetchAllFoods(foodFiter FoodFilter) ([]Food, int64, error) {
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
	WHERE (
		$1::TEXT IS NULL
		OR f.name ILIKE '%' || $1 || '%'
		OR EXISTS (
			SELECT 1
			FROM food_ingredients fi
			JOIN ingredients i ON i.id = fi.ingredient_id
			WHERE fi.food_id = f.id
			AND i.name ILIKE '%' || $1 || '%'
		)
	)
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
    CASE WHEN $8 = 'price' AND $9 = 'asc'
        THEN f.estimated_price END ASC NULLS LAST,

    CASE WHEN $8 = 'price' AND $9 = 'desc'
        THEN f.estimated_price END DESC NULLS LAST,

    CASE WHEN $8 = 'name' AND $9 = 'asc'
        THEN f.name END ASC,

    CASE WHEN $8 = 'name' AND $9 = 'desc'
        THEN f.name END DESC,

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

func fetchFood(id uuid.UUID) (*FoodDetailsResponse, error) {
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

func fetchRelatedFoods(id uuid.UUID, limit int) ([]Food, error) {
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
    WHERE f.id <> $1
    ORDER BY
        (
            CASE WHEN f.category_id = (
                SELECT category_id FROM foods WHERE id = $1
            ) THEN 4 ELSE 0 END
            +
            CASE WHEN f.cuisine = (
                SELECT cuisine FROM foods WHERE id = $1
            ) THEN 2 ELSE 0 END
            +
            CASE WHEN f.food_type = (
                SELECT food_type FROM foods WHERE id = $1
            ) THEN 2 ELSE 0 END
        ) DESC,
        ABS(
            COALESCE(f.estimated_price, 0) -
            COALESCE(
                (SELECT estimated_price FROM foods WHERE id = $1),
                0
            )
        ) ASC,
        f.id ASC
    LIMIT $2
`

	rows, err := db.DBpool.Query(db.Ctx, query, id, limit)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	relatedFoods := make([]Food, 0)

	for rows.Next() {
		var relateFood Food
		err := rows.Scan(&relateFood.ID, &relateFood.Name, &relateFood.Slug, &relateFood.Description, &relateFood.EstimatedPrice, &relateFood.Currency, &relateFood.CategoryID, &relateFood.Category, &relateFood.ImageURL, &relateFood.FoodType, &relateFood.Cuisine, &relateFood.ServingSize, &relateFood.PrepTimeMinutes)

		if err != nil {
			return nil, err
		}

		relatedFoods = append(relatedFoods, relateFood)
	}

	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return relatedFoods, nil

}
