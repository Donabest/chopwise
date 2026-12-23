# Milestone 7 — Catalogue Management and Future Submissions

## Current approach
Public users are read-only. They browse and view foods; they cannot edit or delete catalogue records.

Initially, maintain catalogue data directly in PostgreSQL/pgAdmin as the trusted administrator.

## Future user food submissions
If submissions are introduced:
- Create a separate submission table/model; do not let users write directly to `foods`.
- Track status: pending, approved or rejected.
- Validate names, descriptions, categories and image URLs.
- Check for duplicate candidates.
- Require admin review before publication.
- Approved submissions enter the public catalogue through a controlled process.
- Users still cannot edit or delete published catalogue records unless product requirements change.

## Future private admin capabilities
- Create/update food records
- Manage categories, ingredients and meal types
- Attach ingredients and meal types
- Review submissions
- Update price estimates and price-check dates
- Feature/unfeature catalogue items

Protect all write operations with backend authorization.

## Security principle
Hiding controls in the frontend is not authorization. The backend must reject unauthorized writes.

## Completion checklist
- [ ] Public API remains read-only.
- [ ] Catalogue management is private.
- [ ] Future submissions are stored separately.
- [ ] Approval is required before publication.
- [ ] Admin writes require backend authorization.
