# Milestone 5 — Rule-based Recommendations and Budget

## Goal
Recommend foods using transparent rules and catalogue data, not AI.

## Possible inputs
- Budget in NGN
- Optional meal type
- Optional category, cuisine or food type
- Number of people/servings if serving-based pricing is supported
- Optional exclusions/preferences

## Initial rules
1. If a hard budget guarantee is required, exclude foods with missing prices or clearly label them unpriced.
2. Select foods whose estimated cost fits the budget.
3. Rank using documented rules such as price fit, variety or selected filters.
4. Return estimated price and assumptions with each result.
5. Do not claim household affordability unless price basis and serving count support it.

## Modes
- **I Get Money:** higher-price band with configurable threshold.
- **I No Get Money:** lower-price band with configurable threshold.
- **My Budget:** return foods fitting a budget. First define whether budget is per dish, per serving or for a group.
- **Surprise Me:** random option, optionally constrained by budget and meal type.

## Price data improvements
Before relying heavily on recommendations, consider:
- price source/source description
- `price_checked_at`
- price basis (per plate, bowl, serving)
- location/market context where prices vary

Do not claim current market accuracy without current evidence. Prices become stale.

## Similar-food logic
Do not use shared ingredients as the sole similarity signal. Prefer category, food type, cuisine, meal style and price band. Ingredients may be an additional signal.

## Completion checklist
- [ ] Budget semantics are defined.
- [ ] Price basis is defined and visible.
- [ ] Missing/stale prices are handled honestly.
- [ ] Rules are deterministic and testable.
- [ ] Results explain why a food matched.
- [ ] Thresholds are configurable.
