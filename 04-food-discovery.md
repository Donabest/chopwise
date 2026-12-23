# Milestone 4 — Food Discovery

## Goal
Offer simple discovery experiences using catalogue data and deterministic application logic. No AI is involved.

## Discovery modes
- **I Get Money** — higher-price food discovery.
- **I No Get Money** — lower-cost food discovery.
- **Surprise Me** — random food discovery.
- **My Budget** — food suggestions constrained by a budget.

## Endpoints to consider
- `GET /foods/random` — one or more random foods.
- `GET /foods/featured` — curated featured foods.
- `GET /foods/by-meal?meal_type_id=...` — optional shortcut; main list filtering may already cover this, so avoid unnecessary duplicate endpoints.
- Category browsing can use `GET /foods?category_id=...`.

## Rules
- Define price bands explicitly and make thresholds configurable.
- Featured should mean intentionally curated or selected by a documented rule, not automatically expensive.
- Random results should respect applicable filters.
- PostgreSQL `ORDER BY RANDOM()` may be fine for a small catalogue; benchmark if it grows.
- Avoid endpoints that duplicate existing filter behaviour without a clear frontend benefit.

## Completion checklist
- [ ] Each discovery mode has documented behaviour.
- [ ] Featured selection has a clear rule.
- [ ] Random endpoint returns valid catalogue records.
- [ ] Filters/pagination work where relevant.
- [ ] No AI or external model dependency exists.
