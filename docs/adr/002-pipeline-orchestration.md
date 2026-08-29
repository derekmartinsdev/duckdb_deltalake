# ADR-002: Pipeline orchestration with multi-engine codegen

## Status
Proposed

## Context
Currently the transpiler only generates PySpark code. The future vision includes multiple output targets (Airflow DAGs, DuckDB SQL, etc.) and a pipeline orchestrator that ties together multiple `.sieve` files.

The `.pipeline.sieve` file must be able to reference other `.sieve` files, define data sources and sinks, and select the execution engine.

## Proposed Syntax

```
engine spark | airflow | duckdb

position:transform -> df_position
trade:transform -> df_trade
quality:check -> qc_trade

df_position /\ df_trade -> df_position.trade_id = df_trade.trade_id
    select ...

target s3 bucket=... format=delta mode=overwrite
```

### File references (`prefix:type -> alias`)

```
position:transform -> df_position
```

- `position` — file prefix, resolves to `position.transform.sieve`
- `transform` — file type (maps to extension: `.transform.sieve`, `.quality.sieve`, `.schedule.sieve`)
- `-> df_position` — exposes the result (DataFrame in Spark, task in Airflow, CTE in DuckDB) with the given alias
- If `:type` is omitted, defaults to `:transform`

### Engine selection

```
engine spark
```

Selects which codegen backend to use. Future engines:
- `spark` — PySpark `.py` (current)
- `airflow` — Airflow DAG `.py`
- `duckdb` — DuckDB SQL `.sql`

### File role separation

| Extension | Purpose | Has source? | Has sink? |
|-----------|---------|-------------|-----------|
| `.transform.sieve` | Pure transformations | No | No |
| `.quality.sieve` | Data quality rules | No | No |
| `.schedule.sieve` | Scheduling/DAG definitions | No | No |
| `.pipeline.sieve` | Orchestrator | Yes (via `+` refs) | Yes |

## Decision
- `prefix:type -> alias` syntax for cross-file references
- `engine` keyword for multi-engine selection
- Pipeline orchestrator is the `.pipeline.sieve` file
- Transform/quality/schedule files are pure — no source/sink declarations

## Consequences
- Clear separation of concerns: business logic vs orchestration
- Multi-engine support without changing transform/quality files
- Pipeline file becomes the single source of truth for deployment
- Parser must support `@import`-style cross-file resolution
- Codegen must be pluggable per engine (strategy pattern or interface)