# Milestone 8 — Quality, Security and Release Readiness

## API correctness
- Validate UUIDs and query parameters.
- Return appropriate 400, 404 and 500 responses.
- Keep JSON field names consistent.
- Do not expose raw database errors to clients.
- Ensure count and list filters match.
- Return empty arrays as `[]` rather than `null` where appropriate.

## Database correctness
- Use parameterized SQL.
- Prefer explicit SELECT columns over `SELECT *` when scanning into structs.
- Keep `rows.Scan()` order aligned with SELECT order.
- Check `rows.Err()` after iteration.
- Add indexes based on observed query patterns.
- Back up data before destructive schema changes.
- Keep migrations ordered and reproducible.

## Security
- Public users are read-only.
- Do not rely on frontend-hidden controls.
- Protect future admin endpoints with authentication and authorization.
- Keep secrets in environment variables; never commit `.env`.
- Use least-privilege database credentials in deployment.
- Configure CORS intentionally.
- Apply request limits and validation.

## Testing
At minimum:
- Repository tests for filters and detail retrieval.
- Handler tests for validation and status codes.
- Foods with no ingredients or meal types.
- Missing/null prices.
- Pagination and sorting.
- Invalid UUIDs and nonexistent foods.
- Duplicate relationship insertion.

## Release checklist
- [ ] Environment configuration is documented.
- [ ] Migrations run from an empty database.
- [ ] Catalogue seed process is documented.
- [ ] API endpoints are documented.
- [ ] Error and pagination formats are consistent.
- [ ] Critical flows have tests.
- [ ] No unauthorized public write routes exist.
- [ ] Deployment secrets and database access are secured.
