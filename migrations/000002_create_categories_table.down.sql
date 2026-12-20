
-- Restore the original category column
ALTER TABLE foods
ADD COLUMN category VARCHAR(100);

-- Restore category names
UPDATE foods f
SET category = c.name
FROM categories c
WHERE f.category_id = c.id;

-- Remove the foreign key and category reference
ALTER TABLE foods
DROP CONSTRAINT foods_category_id_fkey;

ALTER TABLE foods
DROP COLUMN category_id;

-- Remove categories table
DROP TABLE categories;
