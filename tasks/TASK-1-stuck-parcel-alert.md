# TASK-1: Open a ticket for stuck parcels

**Type:** Feature · **Requested by:** Operations

## Goal

Customers call CS when their parcel stops moving. By then they are already
angry. Caseflow should notice first: when a parcel has had **no new scan
for more than 24 hours**, open a ticket so CS can chase the hub.

## Out of scope

- Notifying the customer.
- Changing SLAs.
- Any change to the dashboard.

## Expected behaviour

- A parcel whose latest scan is **more than 24 hours old** and whose status is
  not final (not `DELIVERED` or `RETURNED`) gets one ticket:
  - category `stuck-parcel`
  - priority `NORMAL`
  - a summary saying how long since the last scan and where it was, e.g.
    `No scan for 30 hours. Last scan: AT_HUB at Hub Jakarta East.`
- Exactly 24 hours is **not** stuck yet.
- A parcel with no scans at all is ignored.
- A parcel that already has an open `stuck-parcel` ticket does not get a second one.
- Delivered and returned parcels never get this ticket.

## Constraints

- No recipient name, phone or address anywhere in the ticket.
- Must not depend on the real time of day when tests run.

## Done when

- [ ] Tests for 23h59m (no ticket) and 24h01m (ticket).
- [ ] Tests for: no scans, final statuses, already has an open ticket.
- [ ] A test proving the summary contains no recipient data.
- [ ] `make check` passes.
- [ ] On the dashboard, **Find problem parcels** opens `stuck-parcel` tickets for CF1002,
      CF1004 and CF1011, and not for CF1003. Running it again opens nothing new.
