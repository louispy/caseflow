# Caseflow

Caseflow is the customer-service ticketing service of a fictional courier.
Tickets come in from CS agents, or are opened automatically by alerts that
watch the parcel tracking feed. Every ticket gets a priority and an SLA
deadline.

All data in this repo is fake.

## Run it

Requires Go 1.22 or newer. No other dependencies.

```sh
make run      # starts the service on http://localhost:8080
make check    # lint + tests
```

Open http://localhost:8080 for the dashboard.

## Work to do

- [`LABS.md`](LABS.md): the training missions, in order.
- [`tasks/`](tasks/): the work items the missions refer to (TASK-1 and TASK-2).
