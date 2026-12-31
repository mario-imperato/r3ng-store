# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this repository is

`r3ng-store` (Go module `github.com/mario-imperato/r3ng-store`) is a library of MongoDB
persistence objects — Go structs plus generated DAO code (filters, find/update operations,
field-path constants) — for the r3ng / regattacubed CMS platform. It is a library, not a
runnable service: there is no `main` and no build target beyond `go build ./...`.

Note the module path (`github.com/mario-imperato/...`) differs from the on-disk path
(`.../regattacubed/r3ng/r3ng-store`); use the module path in imports.

## Code generation is the core workflow

Almost every `.go` file under `store/` is **generated** from a YAML schema. The YAML schemas
in `store/_schemas/` are the source of truth. Generation is driven by the external
`tpm-morphia-cli` tool (not vendored here).

- **Regenerate everything:** `cd store/_schemas && ./gen-model.sh`
  Each line runs `tpm-morphia-cli gen entity --schema-file <schema> --name <Entity> --out-dir ../.. --with-format`.
  `--out-dir ../..` places output at the repo root; the `package:` field in each `schema.yml`
  determines the destination directory under `store/`.
- To add or change an entity: edit the per-entity YAML (e.g. `store/_schemas/cms/card.yml`),
  register it in the group's `schema.yml` and in `gen-model.sh`, then re-run `gen-model.sh`.

### Schema layout (`store/_schemas/`)

Each group has a `schema.yml` entry point that lists its entities; individual entities are
separate `.yml` files. `document: true` marks a top-level collection document (gets find/update
ops); without it, an entity is an embeddable struct only (struct + `IsZero` only).

- `commons/` → `store/commons` — shared embeddable structs (Href, FileRef, FileInfo, SysInfo, UserRole, App, pairs).
- `cms/` → `store/cms/{card,fileset}` — Card and FileSet documents plus their embedded structs (Content, Validity).
- `system/` → `store/system/{domain,site,user,session,sequence,keyvaluepackage}` — platform/core entities.
- `s3-events/` → `store/s3event` — ObjectStoreEvent (AWS Lambda S3 event payloads).

### Editing generated code: the `@tpm-schematics` region rule

This is the single most important constraint. Generated files contain paired markers:

```go
// @tpm-schematics:start-region("top-file-section")
...
// @tpm-schematics:end-region("top-file-section")
```

**Only code inside these regions survives regeneration.** Everything outside them is
overwritten by the next `gen-model.sh` run. Hand-written constants, helper methods, custom
filter logic, and enum values (e.g. the `ProfileCarousel`/`FormResponseOK` consts in
`store/cms/card/card.go`, or the custom filter in `FindByPk`) all live inside regions.
When adding hand-written code to a generated file, place it inside the appropriate region or
it will be lost. Fully hand-written files (no markers, e.g. `store/system/sequence/sequence-ops.go`,
`buf-range.go`, `store/definitions.go`) are safe to edit anywhere.

### Per-entity generated file set

For a document entity `X`: `x.go` (struct + `IsZero`), `x-filter.go` + `x-filter-methods.go`
(query builder), `x-find-ops.go` (`FindByPk`/`Find`/`FindFirst`), `x-update.go` +
`x-update-methods.go` + `x-update-ops.go` (update builders), `x-paths.go` (BSON field-path
string constants, with `%d`/`%s` placeholders for array indices and map keys), and
`x-readme.md`.

## Build, test, lint

- Build: `go build ./...`
- Format (generation already runs gofmt via `--with-format`): `gofmt -w .`
- **Tests require a live MongoDB.** `store/main_test.go` initializes a connection via
  `tpm-mongo-common/mongolks` from environment variables — tests panic in `TestMain` without them:
  `MONGODB_HOST_ENV`, `MONGODB_DB_ENV`, `MONGODB_USR_ENV`, `MONGODB_PWD_ENV`,
  `MONGODB_AUTHSRC_ENV`, `MONGODB_SECURITY_PROTOCOL`, `MONGODB_SKPVER_ENV`.
- Run all tests: `go test ./...`
- Run a single test: `go test ./store -run TestSequence -v`

## Database bootstrap scripts

`_scripts/` holds `mongosh` scripts that seed a fresh database, run in numeric order by
`_scripts/r3ng-store-setup.sh` (domain → site → user → system-kv → session → sequences →
indexes). `r3ng-store-drop.sh` tears it down. These target a connection string set inside the
shell script.

## Dependency note (`tpm-*` modules)

`tpm-common`, `tpm-mongo-common` (and the `tpm-morphia-cli` generator) are internal
GPA-Gruppo-Progetti-Avanzati modules maintained in their own repositories. Do not modify them
from this repo; to change one, bump its version in `go.mod` and `go mod tidy` here only after
the dependency has been released separately.
