package category

import "chopwise/db"

func fetchFoodCategories() ([]Categories, error) {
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
