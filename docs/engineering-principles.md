# Engineering Principles

## TDD

This project should be developed test-first where practical.

Preferred loop:

```text
Red: write a failing test
Green: implement the smallest useful behavior
Refactor: improve structure without changing behavior
```

Testing priority:

- Domain logic: high coverage, fast unit tests
- Application services: unit tests with fake repositories/providers
- HTTP handlers: focused contract tests
- Frontend: component and workflow tests after UI stabilizes
- Infrastructure: plan/validation tests where tooling supports it

## DDD

The backend should be organized around business domains, not technical buckets only.

Initial bounded contexts:

- Market: quotes, candles, indicators, market overview
- Watchlist: user-selected symbols
- Analysis: AI-assisted stock and market interpretation
- Alert: price and signal rules
- Report: generated market and stock reports

Layer direction:

```text
cmd
  -> interfaces/http
    -> application
      -> domain
```

Rules:

- Domain packages should not depend on HTTP, database, AWS, or LLM SDKs.
- Application services orchestrate use cases.
- Infrastructure adapters can be swapped without changing domain behavior.
- AI output must be treated as an interpretation layer, not as source-of-truth market data.

