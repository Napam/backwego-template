# Agent guide

See [README.md](README.md) for setup and layout. [Taskfile.yml](Taskfile.yml) is
the command reference. Use `mise exec -- task ...` if Task is outside `PATH`.

## Commands

- `task dev` stays running. If the live-reload port 6901 is in use, stop the
  old session before starting another.
- Run `task check` before handing off code changes. Use `task test` for Go
  tests, `task check.go` or `task check.web` for targeted checks, and `task fix`
  for formatting and lint fixes.
- Use Task for checks on a fresh clone; it generates templ code before Go runs.
- Use `tmp/` for scratch files, `plans/local/` for private working plans, and
  `plans/` for shared plans. Run `scripts/rename.sh` only when asked.

## Conventions

- Edit `.templ`, SQL and web sources directly. Leave `*_templ.go` and
  `web/static/` to the build. After changing migrations or queries, run
  `task gen.db` and include the regenerated `db/generated/sqlc/` in the change.
- Change the database schema through goose migrations. Leave applied
  migrations intact and add a new one.
- Keep `MigrationsFS`, `StaticRootPath` and `SetupStatic` in sync across
  `files_embed.go` and `files_noembed.go`.
- Use `backwegotemplate.StaticRootPath("static/...")` for assets in templ;
  production URLs are content-hashed.
- Load the shared `bundle.js` synchronously in `<head>` and page scripts with
  `defer`. Page scripts must not import web components from `web/lib/`;
  the shared bundle already registered them. Utility imports duplicate code.
- Put SVG icons in `web/lib/web-components/icons/`. Prefer Tailwind utilities;
  use `twJoin` for class joins and `twMerge` when classes conflict.
- Handle query errors. Test Go behavior changes alongside the code; use
  `cmd/serve/main_test.go` as the route test example.
- Use short, lowercase, imperative commit subjects.
