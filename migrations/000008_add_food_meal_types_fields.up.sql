CREATE TABLE food_meal_types (
    food_id UUID NOT NULL,
    meal_type_id UUID NOT NULL,

    PRIMARY KEY (food_id, meal_type_id),

    FOREIGN KEY (food_id) REFERENCES foods(id),
    FOREIGN KEY (meal_type_id) REFERENCES meal_types(id)
);