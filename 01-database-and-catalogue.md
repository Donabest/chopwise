# Milestone 1 — Database and Food Catalogue

## Goal
Create a reliable relational catalogue for food discovery and recommendations.

## Core tables

### `foods`
Suggested fields:
- `id UUID PRIMARY KEY`
- `name`, `slug`, `description`
- `estimated_price BIGINT NULL`
- `currency`
- `image_url`
- `category_id UUID`
- `food_type`, `cuisine`, `serving_size`
- `prep_time_minutes INTEGER NULL`
- `created_at`, `updated_at`

### `categories`
Reusable food categories such as Rice, Soup and Swallow. Use UUID primary key and required unique name/slug.

### `ingredients`
Reusable ingredient records with UUID primary key, required unique name, slug, optional description/image URL and timestamps.

### `food_ingredients`
Many-to-many relationship:
- `food_id UUID`
- `ingredient_id UUID`
- `quantity NUMERIC(10,2) NULL`
- `unit VARCHAR(30) NULL`
- composite primary key `(food_id, ingredient_id)`
- foreign keys to foods and ingredients

### `meal_types`
Stores Breakfast, Lunch, Dinner, Snack and Any time:
- UUID primary key
- `name VARCHAR(50) NOT NULL UNIQUE`

### `food_meal_types`
Many-to-many relationship:
- `food_id UUID`
- `meal_type_id UUID`
- composite primary key `(food_id, meal_type_id)`
- foreign keys to foods and meal_types

## Modelling rules
- One food can have many ingredients and many meal types.
- One ingredient or meal type can link to many foods.
- Do not store comma-separated lists in one column.
- Keep ingredient quantities nullable until reliable serving-based quantities exist.
- Do not infer similarity solely from shared ingredients.
- Public users cannot delete catalogue records. Keep restrictive foreign-key behaviour unless an admin workflow establishes another need.

## Catalogue data
Aim to maintain name, slug, description, category, food type, cuisine, serving size, meal types, ingredients, image, estimated price/currency and supported preparation time.

Use consistent labels (e.g. `Nigerian`). Treat sample prices and preparation times as unverified estimates. Use real, permitted image URLs.

## Migration policy
- Migrations change schema: tables, columns, indexes and constraints.
- Do not create a migration for every new food or ingredient; those are data.
- After a migration is applied to a persistent database, prefer a new corrective migration over editing the old one.
- Check existing data before adding `NOT NULL` or `UNIQUE`.
- Back up valuable data before destructive migrations.

## Completion checklist
- [ ] Six tables exist with correct types and constraints.
- [ ] Foreign keys and composite primary keys work.
- [ ] Catalogue seed data exists.
- [ ] Food-ingredient relationships exist.
- [ ] Food-meal-type relationships exist.
- [ ] Duplicate/null classification data has been checked.
- [ ] Unverified price/time values are treated as estimates.
