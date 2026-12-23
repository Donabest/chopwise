# Milestone 2 — Read-only Catalogue API

## Goal
Expose a stable read-only catalogue API. Public users can browse and view foods, but cannot edit or delete catalogue records.

## Endpoints
- `GET /foods` — paginated food list.
- `GET /foods/:id` — one food with full details.
- `GET /categories` — available categories.
- Optional later: `GET /ingredients` and `GET /meal-types` if the frontend needs standalone filter options.

## List response
Keep it lightweight: id, name, slug, description/short description, estimated_price, currency, category, image_url, food_type, cuisine, serving_size and prep_time_minutes where available.

Do not include ingredients or meal_types in the normal list response.

## Detail response
`GET /foods/:id` returns common food fields plus:
- `ingredients`: ingredient objects (id, name, quantity, unit)
- `meal_types`: array of names or objects, according to the chosen API contract

Use separate response models:
- `Food` — internal/domain model.
- `FoodListResponse` — list endpoint DTO.
- `FoodDetailsResponse` — common fields plus ingredients and meal types.

## Responsibilities
- Repository: SQL and typed data retrieval.
- Handler: parse HTTP input, call application logic, map DTOs and write responses.
- Use explicit SELECT columns and keep `rows.Scan()` order identical.
- Check query, scan, iteration and JSON unmarshalling errors.
- Map `pgx.ErrNoRows` to 404; invalid UUID to 400.

## Response consistency
Use predictable JSON names and pagination keys. Suggested list envelope:
```json
{
  "data": [],
  "meta": {
    "page": 1,
    "limit": 10,
    "total": 0,
    "total_pages": 0
  }
}
```
Do not expose raw database errors to clients.

## Completion checklist
- [ ] List endpoint returns only list fields.
- [ ] Detail endpoint returns ingredients and meal types.
- [ ] Unknown UUID returns 404; invalid UUID returns 400.
- [ ] Pagination metadata uses snake_case JSON tags.
- [ ] Public create/update/delete routes do not exist.
