# TASK-2: Open a ticket when COD collected doesn't match

**Type:** Feature · **Requested by:** Finance

## Goal

For cash-on-delivery parcels, the courier collects money from the recipient.
When a delivered parcel's collected amount is different from the expected
amount, Finance needs CS to investigate quickly.

## Expected behaviour

- A parcel that is `DELIVERED`, has a COD amount above zero, and whose
  collected amount differs from it, gets one ticket:
  - category `cod-mismatch`
  - priority `HIGH`
  - a summary with both amounts in rupiah, e.g.
    `COD mismatch: expected Rp250000, collected Rp200000.`
- Non-COD parcels (COD amount 0) are ignored.
- Parcels that are not delivered yet are ignored.
- A parcel that already has an open `cod-mismatch` ticket does not get a second one.

## Constraints

- No recipient name, phone or address anywhere in the ticket.

## Done when

- [ ] Tests for: mismatch, exact match, non-COD, not delivered yet.
- [ ] A test proving the summary contains no recipient data.
- [ ] `make check` passes.
- [ ] On the dashboard, **Find problem parcels** opens a `cod-mismatch` ticket for CF1008 only.
