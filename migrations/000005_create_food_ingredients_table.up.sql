CREATE TABLE food_ingredients (
    food_id UUID NOT NULL,
    ingredient_id UUID NOT NULL,
    quantity NUMERIC(10,2),
    unit VARCHAR(30),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (food_id, ingredient_id),

    FOREIGN KEY (food_id) REFERENCES foods(id),
    FOREIGN KEY (ingredient_id) REFERENCES ingredients(id)
);