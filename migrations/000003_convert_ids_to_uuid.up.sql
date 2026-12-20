-- Generate UUIDs for existing categories
ALTER TABLE categories
ADD COLUMN new_id UUID DEFAULT gen_random_uuid();

-- Generate UUIDs for existing foods
ALTER TABLE foods
ADD COLUMN new_id UUID DEFAULT gen_random_uuid();

-- Prepare UUID foreign keys
ALTER TABLE foods
ADD COLUMN new_category_id UUID;

-- Map existing food categories to their new UUIDs
UPDATE foods f
SET new_category_id = c.new_id
FROM categories c
WHERE f.category_id = c.id;

-- Remove existing foreign key
ALTER TABLE foods
DROP CONSTRAINT foods_category_id_fkey;

-- Remove existing primary keys
ALTER TABLE foods DROP CONSTRAINT foods_pkey;
ALTER TABLE categories DROP CONSTRAINT categories_pkey;

-- Remove old ID columns
ALTER TABLE foods DROP COLUMN id;
ALTER TABLE foods DROP COLUMN category_id;
ALTER TABLE categories DROP COLUMN id;

-- Rename new UUID columns
ALTER TABLE foods RENAME COLUMN new_id TO id;
ALTER TABLE foods RENAME COLUMN new_category_id TO category_id;
ALTER TABLE categories RENAME COLUMN new_id TO id;

-- Set UUID defaults
ALTER TABLE foods
ALTER COLUMN id SET DEFAULT gen_random_uuid();

ALTER TABLE categories
ALTER COLUMN id SET DEFAULT gen_random_uuid();

-- Restore primary keys
ALTER TABLE foods ADD PRIMARY KEY (id);
ALTER TABLE categories ADD PRIMARY KEY (id);

-- Restore foreign key relationship
ALTER TABLE foods
ADD CONSTRAINT foods_category_id_fkey
FOREIGN KEY (category_id) REFERENCES categories(id);

-- Make UUID columns mandatory
ALTER TABLE foods ALTER COLUMN category_id SET NOT NULL;
ALTER TABLE foods ALTER COLUMN id SET NOT NULL;
ALTER TABLE categories ALTER COLUMN id SET NOT NULL;