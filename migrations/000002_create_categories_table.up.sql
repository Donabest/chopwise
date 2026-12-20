
-- 1. Create categories table
CREATE TABLE categories (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    slug VARCHAR(120) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Move existing category names into categories
INSERT INTO categories (name, slug)
SELECT DISTINCT
    category,
    TRIM(BOTH '-' FROM REGEXP_REPLACE(
        LOWER(TRIM(category)),
        '[^a-z0-9]+',
        '-',
        'g'
    ))
FROM foods;

-- 3. Add category_id to foods
ALTER TABLE foods
ADD COLUMN category_id BIGINT;

-- 4. Connect existing foods to their categories
UPDATE foods f
SET category_id = c.id
FROM categories c
WHERE f.category = c.name;

-- 5. Make category_id mandatory
ALTER TABLE foods
ALTER COLUMN category_id SET NOT NULL;

-- 6. Add foreign key
ALTER TABLE foods
ADD CONSTRAINT foods_category_id_fkey
FOREIGN KEY (category_id) REFERENCES categories(id);

-- 7. Remove old category column
ALTER TABLE foods
DROP COLUMN category;
