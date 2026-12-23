# Chopwise — Implementation Roadmap

## Product definition
Chopwise is a Nigerian-first food discovery and recommendation platform. It helps people discover foods and find options that fit their preferences and budget. It is not a recipe-teaching app, food-delivery marketplace, grocery marketplace, calorie tracker, or chatbot.

**There is no AI component.** The system uses Go application logic and PostgreSQL queries.

## Product principles
- Build in small, testable milestones.
- PostgreSQL is the source of truth for catalogue data.
- Store catalogue records in the database, not hardcoded Go arrays.
- Public users are read-only: they browse and view foods.
- Manage catalogue data directly in PostgreSQL initially.
- Future user food submissions must be reviewed and approved before publication.
- Keep list endpoints lightweight; return ingredients and meal types only from food details.
- Use UUID identifiers and integer NGN amounts, not floating-point money.
- Do not present unverified prices or preparation times as facts.

## Stack
- Backend: Go + Gin
- Database: PostgreSQL
- Driver: pgx / pgxpool
- SQL: raw SQL; no ORM required
- Migrations: golang-migrate
- Frontend: Next.js + TypeScript
- Architecture: modular monolith; no microservices without a real need.

## Milestones
1. [Database and food catalogue](01-database-and-catalogue.md)
2. [Read-only catalogue API](02-catalogue-api.md)
3. [Filtering and search](03-filtering-and-search.md)
4. [Food discovery](04-food-discovery.md)
5. [Rule-based recommendations and budget](05-recommendations-and-budget.md)
6. [Stock planner](06-stock-planner.md)
7. [Catalogue management and future submissions](07-catalogue-management.md)
8. [Quality, security and release readiness](08-quality-security-and-release.md)

## Known implementation status
Reported working:
- Go Gin server and PostgreSQL connection.
- Foods and categories tables; UUID identifiers.
- Ingredients and food_ingredients relationship.
- Meal types and food_meal_types relationship.
- `GET /foods` with name search, category UUID, min/max price, sorting and pagination.
- `GET /foods/:id` with nested ingredients and meal types.
- Separate list and detail response models.

Still to verify or implement:
- Final schema constraints and migration consistency.
- API tests and consistent response/error formats.
- Advanced filters and discovery endpoints.
- Rule-based budget recommendations.
- Stock planner.
- Catalogue quality and future admin workflow.
