package mealtype

import "chopwise/db"

func fetchMealTypes() ([]MealTypes, error) {
	query := "SELECT id, name FROM meal_types ORDER BY name ASC"

	rows, err := db.DBpool.Query(db.Ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var mealTypes []MealTypes
	for rows.Next() {
		var mealType MealTypes
		err := rows.Scan(&mealType.ID, &mealType.Name)

		if err != nil {
			return nil, err
		}

		mealTypes = append(mealTypes, mealType)
	}

	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return mealTypes, nil
}
