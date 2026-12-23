# Milestone 3 — Filtering and Search

## Goal
Let users narrow the catalogue using predictable PostgreSQL filters.

## Existing filters (reported working)
- Name search
- Category UUID
- Minimum and maximum price
- Sort by name or price
- Ascending/descending order
- Pagination

## Filters to add
- Cuisine (e.g. Nigerian)
- Food type (e.g. Main dish, Soup)
- Meal type (e.g. Lunch, Dinner)

## Example query
`GET /foods?search=jollof&category_id=<uuid>&min_price=1000&max_price=5000&cuisine=Nigerian&food_type=Main%20dish&meal_type_id=<uuid>&sort_by=price&order=asc&page=1&limit=10`

Use consistent names across handler, filter struct and documentation.

## SQL guidance
- Continue using parameterized SQL.
- Filter meal type with `EXISTS` against `food_meal_types`, avoiding duplicate food rows:
```sql
AND (
  $N::UUID IS NULL
  OR EXISTS (
    SELECT 1
    FROM food_meal_types fmt
    WHERE fmt.food_id = f.id
      AND fmt.meal_type_id = $N
  )
)
```
Replace `$N` with the actual parameter number.
- Add cuisine and food type as optional text conditions.
- Main query and count query must use identical filters.
- Validate `sort_by` and `order` with allowlists in Go; never accept arbitrary SQL identifiers from query parameters.
- Validate page >= 1 and limit within a sensible maximum (e.g. 1–100).
- Calculate offset as `(page - 1) * limit`.

## Decisions to make
- Whether search covers only food name or also description/ingredient names. Start with name-only for simplicity.
- How null prices sort.
- Start with one meal_type_id filter unless multiple selections are required.

## Testing
Test each filter alone, combinations, empty results, invalid UUIDs, invalid sort/order, null prices and pagination boundaries.

## Completion checklist
- [ ] Filter struct matches query parameters.
- [ ] Handler parses and validates parameters.
- [ ] Main and count queries share filters.
- [ ] Meal type uses EXISTS.
- [ ] Sorting is allowlisted.
- [ ] Tests cover combinations and invalid input.
