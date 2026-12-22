ALTER TABLE meal_types
DROP CONSTRAINT meal_types_name_unique;

ALTER TABLE meal_types
ALTER COLUMN name DROP NOT NULL;