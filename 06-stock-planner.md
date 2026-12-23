# Milestone 6 — Stock Planner

## Goal
Suggest foodstuffs and quantities to stock for a person or household over a selected period and budget.

This is a later module. Build it after catalogue, price basis and core discovery are stable.

## Scope
The Stock Planner is not a recipe generator. It recommends food items grouped into types and estimates quantities/costs for a household and period.

Support:
- One person or multiple people
- Staples and broader foodstuffs: grains, proteins, perishables, cooking essentials and more
- Fixed or estimated budget
- Preset or custom planning periods
- Existing inventory
- Preferences and exclusions
- Meal frequency/usage assumptions
- Storage and perishability considerations

## Inputs
- Household size
- Planning duration
- Budget
- Preferences/exclusions
- Existing stock
- Meal frequency or usage assumptions

## Outputs
- Suggested shopping/stock list
- Recommended quantities and units
- Estimated total cost
- Budget remaining or shortfall
- Estimated coverage period
- Variety/category breakdown
- Assumptions and price freshness

## Data model
The prepared-food `foods` table may not be suitable for stock planning. Consider a separate stock-item catalogue with:
- item name and category
- unit of measure
- typical consumption rate
- package size
- estimated price and price basis
- storage class/perishability
- supported shelf-life estimate

## Rules
- Do not present assumed consumption rates as facts.
- Show assumptions and allow quantity adjustment.
- Handle perishables differently from long-life staples.
- Report when a budget cannot reasonably cover the requested duration.
- Start with transparent rules and simple calculations.

## Completion checklist
- [ ] Inputs and planning semantics are defined.
- [ ] Stock-item data model is designed.
- [ ] Quantity calculations are documented.
- [ ] Budget calculations use integer NGN.
- [ ] Perishability/storage assumptions are represented.
- [ ] Output explains assumptions and coverage.
