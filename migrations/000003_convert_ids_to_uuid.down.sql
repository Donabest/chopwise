ALTER TABLE foods DROP CONSTRAINT foods_category_id_fkey;

ALTER TABLE foods ADD COLUMN old_id BIGINT GENERATED ALWAYS AS IDENTITY;
ALTER TABLE categories ADD COLUMN old_id BIGINT GENERATED ALWAYS AS IDENTITY;
ALTER TABLE foods ADD COLUMN old_category_id BIGINT;

UPDATE foods f
SET old_category_id = c.old_id
FROM categories c
WHERE f.category_id = c.id;

ALTER TABLE foods DROP CONSTRAINT foods_pkey;
ALTER TABLE categories DROP CONSTRAINT categories_pkey;

ALTER TABLE foods DROP COLUMN category_id;
ALTER TABLE foods DROP COLUMN id;
ALTER TABLE categories DROP COLUMN id;

ALTER TABLE foods RENAME COLUMN old_id TO id;
ALTER TABLE foods RENAME COLUMN old_category_id TO category_id;
ALTER TABLE categories RENAME COLUMN old_id TO id;

ALTER TABLE foods ADD PRIMARY KEY (id);
ALTER TABLE categories ADD PRIMARY KEY (id);

ALTER TABLE foods
ADD CONSTRAINT foods_category_id_fkey
FOREIGN KEY (category_id) REFERENCES categories(id);

ALTER TABLE foods ALTER COLUMN category_id SET NOT NULL;