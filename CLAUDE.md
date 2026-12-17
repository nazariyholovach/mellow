# Mellow

Mellow is a drawing app for education and professional work: explaining a topic or an architecture
by drawing it.

## Tech stack

| Area     | Stack                                                                                                             |
| -------- | ----------------------------------------------------------------------------------------------------------------- |
| Backend  | Go, net/http, GraphQL (gqlgen), PostgreSQL, sqlc (SQL-to-Go code generation), Atlas (migrations), testify (tests) |
| Frontend | TypeScript, React, TanStack Query, TanStack Router, Axios, Sass                                                   |
| Landing  | Next.js, for the server-rendered pages that attract customers                                                     |

## Architecture

| Path        | Holds                         |
| ----------- | ----------------------------- |
| `apps/api`  | backend application           |
| `apps/web`  | frontend application          |
| `packages/` | shared packages and utilities |

## Commands

Everything runs through the `Makefile`; `make help` lists all targets.

| Command                           | Does                                                                      |
| --------------------------------- | ------------------------------------------------------------------------- |
| `make up`                         | start the services in Docker                                              |
| `make test`                       | run the tests                                                             |
| `make lint`                       | run the linter                                                            |
| `make format`                     | format all code with `go fmt` and Prettier                                |
| `make sqlc`                       | regenerate Go code from `apps/api/sql/queries`                            |
| `make graphql`                    | regenerate GraphQL code from `apps/api/internal/transport/graphql/schema` |
| `make migrate-create name=<name>` | generate a migration from `apps/api/sql/schema.sql`                       |
| `make migrate-apply`              | apply pending migrations                                                  |

## Database

Change the schema in `apps/api/sql/schema.sql`, then run `make migrate-create` and `make sqlc`.
Never write migrations by hand.

## Rules

- Read and understand the existing code before changing it, so nothing gets duplicated.
- Follow the existing patterns and conventions before introducing new ones.
- Write simple, readable, self-descriptive code instead of comments that explain what is going on.
- Run `make lint` and `make test` before calling a change done.
