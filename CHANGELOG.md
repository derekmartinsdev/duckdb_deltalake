# Changelog

All notable changes to the DuckDB DeltaLake Spark Transpiler.

## [Unreleased] — feat/spark-transpiler

### Added

- **Lexer** (`token/`, `lexer/`): indentation-aware tokenizer supporting identifiers, keywords, strings, numbers, operators, dots, pipes, arrows, and join symbols (`/\`).
- **Parser** (`parser/`, `ast/`): recursive descent parser producing an AST from `.sieve` DSL files.
- **Codegen** (`codegen/`): PySpark Python code generator from AST.
- **CLI** (`cmd/transpiler/`): entry point — `transpiler <input.sieve>`, auto-detects file type from extension.
- **S3 delta source reads**: `from s3 bucket/region/prefix/format delta`.
- **Derived sources**: `from otherSection` — reuses a previously defined DataFrame.
- **JSON struct extraction**: `json select message` → `F.get_json_object(F.col("message"), "$.field")`.
- **JSON explode**: `json explode message.path array` → `F.explode(F.from_json(F.get_json_object(...), "array<string>"))`.
- **JSON extract**: `json extract col.path array` → explode from existing column.
- **Computed columns**: `quantity * price financeiro decimal(18,2)` → `(F.col("quantidade") * F.col("preco")).cast("decimal(18,2)")` emitted as `.withColumn()` after select, referencing already-cast aliases.
- **Join syntax**: `A /\ B -> cond, left` and `A (alias) /\ B (alias) -> cond` with inner/left/right join types.
- **Select statements**: `select path alias type` with optional commas and types.
- **Transform chain**: `transform alias = source | cast(...) | default(...) | replace(...) | prefix(...) | hash()`.
- **Sink to S3**: `to s3 bucket/region/prefix/format delta mode overwrite|append|merge partitioned by col1, col2, col3`.
- **Date functions**: `year()`, `month()` → `F.date_format()`, `day()` → `F.dayofmonth()`.
- **File extension support**: `.pipeline.sieve`, `.transform.sieve`, `.quality.sieve`, `.schedule.sieve`.
- **Makefile**: `build`, `test`, `vet` targets.
- **`.gitignore`**: ignores binary, IDE files.

### Created

| File | Lines | Purpose |
|------|-------|---------|
| `go.mod` | 3 | Go 1.27 module |
| `token/token.go` | 115 | Token types + keyword map |
| `lexer/lexer.go` | 229 | Indentation-aware tokenizer |
| `ast/ast.go` | 117 | AST node definitions |
| `parser/parser.go` | 727 | Recursive descent parser |
| `codegen/codegen.go` | 362 | PySpark code generator |
| `cmd/transpiler/main.go` | 56 | CLI entry point |
| `Makefile` | 11 | Build/test/vet targets |
| `.gitignore` | 4 | Ignore patterns |
| `test.pipeline.sieve` | 117 | End-to-end test DSL |

### Design Decisions

- **Zero external dependencies**: only Go stdlib (`fmt`, `strings`, `os`).
- **Indentation-based section detection**: sections start at column 1, body at column 5+.
- **JSON extraction**: uses `get_json_object` + `from_json` pattern, not struct column access.
- **Computed columns**: emitted as separate `.withColumn()` after the `.select()` to ensure type casts are applied before arithmetic.
- **Derived sources**: when `from` references a section name, fields use `F.col()` directly (no `get_json_object`).
- **Transform defaults**: use `F.coalesce()` instead of `F.when().isNull()`.

### Not Yet Implemented

- Airflow DAG generation (`.schedule.sieve`)
- Data quality rules (`.quality.sieve`)
- Transform-only pipelines (`.transform.sieve`)
- Pipeline orchestration (`.pipeline.sieve` referencing other `.sieve` files) — see [ADR-002](./docs/adr/002-pipeline-orchestration.md)
- Additional operators beyond `*` (multiplication)
- `$` path shorthand in `get_json_object` (always generates `$.` prefix)
- Multi-engine codegen (Spark, Airflow, DuckDB) — see [ADR-002](./docs/adr/002-pipeline-orchestration.md)
- Auto-tuning suggestions (shuffle partitions, broadcast threshold, storage memory) — see [ADR-002](./docs/adr/002-pipeline-orchestration.md)
- ⚠️ Error reporting needs improvement — see [docs/lexer.md](./docs/lexer.md)