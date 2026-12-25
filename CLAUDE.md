# kun-galgame-stickers (sticker / emoji pack) — AI Agent Project Guide

## 铁律 (Iron Rules — non-negotiable; these override every other guideline in this file)

1. **No background gradients in any UI, ever.** Never use gradient backgrounds in UI design (`bg-gradient-*`, `from-*/via-*/to-*`, `linear-gradient()`, `radial-gradient()`, `conic-gradient()`, etc.); use solid colors from the project's palette.
2. Prefer KunUI components (`KunButton`, `KunCard`, `KunModal`, …). Do not change KunUI itself — report bugs or missing pieces to the user.

A galgame **emoji pack** site. pnpm workspace: **Nuxt 4 + KunUI** frontend (`apps/web`) and **Go `net/http`** API (`apps/api`). i18n is `@nuxtjs/i18n` (`zh-cn` default, `/en`, `/ja`). Database is PostgreSQL `kungalgame_sticker` via sqlc + pgx; schema changes are SQL files in `apps/api/migrations`. Authentication is an **OAuth RP** of nextmoe-infra (BFF httpOnly cookies; protocol endpoints are RFC-only). Cross-service contracts belong to infra, see `../nextmoe-infra`.

Frontend layout follows kaguya-web practices: thin SFCs, domain code in `app/features/<domain>/`, `kunFetch` as the only API entry. Backend layout: `internal/platform/<domain>/{dto,handler,model,repository,service}`; handlers own HTTP, services do not import `net/http` server types.

- **Routes** are `http.ServeMux` patterns in `internal/app/router.go` (site) and `face.go` (public face). An endpoint returns `(any, *errors.AppError)` or `(any, *problem.Problem)` and never writes the response itself; `response.Handle` / `problem.Handle` do. Only the streaming downloads are plain `http.HandlerFunc`s.
- **SQL** lives in `internal/platform/<domain>/repository/queries/*.sql`. `repository/db/` is generated: never edit it, run `pnpm generate` after changing a query **or a migration** and commit the result. Hand-written repository code is for transactions and result shaping only.
- **Updates name their columns.** Never write back a whole row that was read earlier: it reverts counters changed in between.
- **Pass the request's `ctx`** into every query and upstream call. Writes run behind `middleware.Detach`, so a closed tab does not stop one half way.
- **Rate limits count visitors**, by infra's rule: `CF-Connecting-IP`, believed only from a private peer (`middleware/limit.go`). A server-side call made for a visitor must pass that header on, as `kunFetch` does.
- **Cookies are not evidence.** The access token's signature is not verified here; only the sealed user cookie or the OP's userinfo says who someone is.

## Core Engineering Principles

> Shared baseline across all KUN Galgame repositories. Defaults, not dogma — apply judgment.

1. All commit messages must be written entirely in English.
2. All code comments must be written entirely in English.
3. Keep each source file under ~500 lines where practical; once a file grows past ~300 lines, consider splitting it (a guideline, not a hard rule).
4. Write every frontend function as an arrow function; compose/merge class names with `cn` wherever practical.
5. Deliberately balance elegant modularity against necessary duplication — choose per case instead of always favoring either.
6. Constantly verify that frontend and backend agree on the data: field shapes and response formats must match what each side expects. House envelope is `{ code, message, data }` with `code === 0` on success.
7. After every change, watch for unintended side effects elsewhere.
8. If a change requires running a migration, tell the user explicitly at the end — which command, and against which database.
9. Always seek the most modern, elegant solution that fits the project's current state; consult the latest official docs and resources online when useful.
10. Never let the pursuit of elegance or modularity make the code complex or hard to follow, and don't write over-defensive code.

## Database schema changes → migration reminder is mandatory

Whenever this change adds or edits `apps/api/migrations` (or otherwise changes the Postgres schema), **at the end of the task you must explicitly tell the user: whether the production schema needs to be synced, and which command to run** (`pnpm migrate` / `go run ./cmd/migrate -dir up` against `kungalgame_sticker`). Skipping it → production code reads a column that does not exist → outage (cf. the 2026-06 infra moemoepoint distribution outage: a missing column left the whole site unable to receive moemoepoint for ~29h).
