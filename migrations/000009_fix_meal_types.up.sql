ALTER TABLE meal_types
ALTER COLUMN name SET NOT NULL;

ALTER TABLE meal_types
ADD CONSTRAINT meal_types_name_unique UNIQUE (name);