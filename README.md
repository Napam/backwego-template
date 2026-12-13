# Backwego Template

Opinionated template for SSR-first Go apps: templ for HTML, tailwindcss for
styling, Lit for web components, sqlite for data, goose for migrations.
Production builds a single binary with embedded assets. Local development uses
mise and a live-reload server.

It's a base for hypermedia-driven applications, and pairs well with frameworks
like [htmx](https://htmx.org/).

## Quickstart

1. Use GitHub's **Use this template** button and clone your new repo. To try
   the example app, you can also clone this repo directly:

   ```sh
   git clone --depth 1 https://github.com/Napam/backwego-template
   cd backwego-template
   ```

2. [Install mise](https://mise.jdx.dev/getting-started.html), then run
   `mise install` from the repo root. This installs Go, Bun, Task, and
   golangci-lint from `mise.toml`. Go tools such as templ, sqlc, and goose
   are pinned in `go.mod`.

3. If this is your own project, [rename it](#renaming) before editing source.
   Then start the dev server:

   ```sh
   mise exec -- task dev
   ```

   This installs web dependencies and the Git pre-push hook, then starts the
   watchers. Open [localhost:6901](http://localhost:6901) for live reload. The
   app itself listens on port 6900 by default. Stop the session with Ctrl+C.

With [mise activated](https://mise.jdx.dev/getting-started.html#activate-mise),
run `task` directly. Otherwise, prefix the Task commands below with
`mise exec --`. To install dependencies and the hook without starting the
server, run `task init`.

<details>
<summary>Already manage your own tools?</summary>

Install the versions in `mise.toml` and remove `mise install` from `init` in
`Taskfile.yml`. Run the Task commands directly. `task update.tools` still
requires mise.
</details>

For a production build, run `task build.go`, then
`DB_MIGRATE_ON_START=true ./bin/app` from the repo root. For Docker, use
`task build.docker` to build or `task build.docker.run` to build and run.

## Working with AI agents

[AGENTS.md](AGENTS.md) lists the commands and repo conventions for coding agents.

## Renaming

After `mise install`, run `mise exec -- ./scripts/rename.sh` (or
`./scripts/rename.sh` if the tools are on `PATH`). The wizard asks for a
project name or Go module path and a display name. It rewrites names across
the repo, regenerates build files, and runs the checks.

Start from a clean working tree so you can review the rename on its own.

## How it works

The server renders HTML with templ. Forms POST to the server, which processes
and redirects back. No client-side JS required. Web components enhance where
needed.

To add a page, follow [`web/pages/root.templ`](web/pages/root.templ). Add a route
in `newRouter` in [`cmd/serve/main.go`](cmd/serve/main.go) and call the page's
`Render(r.Context(), w)` method from the handler.

- Production builds embed web assets and migrations into the binary; dev mode
  reads them from disk (details under [Web assets](#web-assets)).
- Web components with shadow DOM and shared TailwindCSS (and working dark mode
  toggling)
- Dockerfile that builds a minimal scratch image

Tech stack:

- [templ](https://templ.guide) - HTML templating
- [tailwindcss](https://tailwindcss.com/) - CSS styling
- [Lit](https://lit.dev/) - web components
- [go-chi](https://github.com/go-chi/chi) - HTTP router
- [goose](https://github.com/pressly/goose) - database migrations
- [sqlc](https://sqlc.dev/) - type-safe database queries
- [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) - pure Go SQLite driver

## Web assets

`web/build.ts` (run automatically by `task dev` on any `.ts` change) produces
two kinds of bundles:

- **Shared bundle:** everything in `web/lib/**/*.ts` becomes a single
  `static/bundle.js`. This is where web components live, and it is loaded
  synchronously in `<head>` so all custom elements are registered before the
  body parses.
- **Page bundles:** a `.ts` file in any other `web/` subdirectory (e.g.
  `web/pages/root.ts`, next to its `.templ`) becomes its own bundle at
  `static/page-files/<dir>/<name>.js`. Load it on just that page:

  ```templ
  <link rel="stylesheet" id="tailwindcss" href={ backwegotemplate.StaticRootPath("static/tailwind.css") }/>
  <script src={ backwegotemplate.StaticRootPath("static/bundle.js") }></script>
  <script defer src={ backwegotemplate.StaticRootPath("static/page-files/pages/root.js") }></script>
  ```

Keep `id="tailwindcss"` on the stylesheet so shadow DOM components can share
it. For a component with slots, follow
[`button-component.ts`](web/lib/web-components/buttons/button-component.ts)
(`StyledLitElement`). For light DOM, follow
[`edit-icon.ts`](web/lib/web-components/icons/edit-icon.ts) (`LightLitElement`).
The shared bundle registers each `@customElement`, so use its tag in templ.

Page files are plain top-level browser code, no exports needed. Avoid
importing from `lib/`: the iife bundle has no code splitting, so each import
duplicates code into the page bundle. Small utility imports are fine if you
accept that. Don't import web components from `lib/`: re-registering an
already-defined custom element throws.

Images and other files served as-is live in `web/assets/`, committed to git;
subdirectories welcome. `web/build.ts` hardlinks every file there into
`web/static/assets/`, mirroring the directory structure (a hardlink, not a
copy, so the repo keeps a single on-disk copy). The `task dev` watcher picks up
asset edits (images, svgs, fonts, favicons) and re-runs the build
automatically.

`web/assets/` is excluded from prettier, eslint, and tsc, so prebuilt
third-party scripts (a copied library, an analytics snippet) can be dropped in
as-is without being reformatted or linted. If it's a normal package, prefer
`bun add` and import it from `lib/` or a page bundle instead.

Reference them in templ with the same helper the bundles use:

```templ
<img src={ backwegotemplate.StaticRootPath("static/assets/gopher-running-filled-white.svg") } alt="Go gopher"/>
```

`StaticRootPath` returns a plain root-relative path in dev and a content-hashed
URL in production (see below), so it works for `src`, `href`, and inline
`style` backgrounds alike.

- Production builds embed the assets into the binary (`//go:embed web/static/*`)
  and `hashfs` content-hashes the URLs for cache busting; dev mode serves them
  straight from disk with `no-store`.
- Don't put files in `web/static/` by hand as it is build output, gitignored and
  wiped on every `task build.go`.
- For icons that should scale or restyle with the theme, use web-component SVG
  icons in `web/lib/web-components/icons/`; `web/assets/` is for images and
  other static files.

## Database

Migrations live in `db/migrations/` (goose format), queries in
`db/queries/*.sql` (sqlc format). To change the schema:

1. Add a migration file to `db/migrations/` (e.g. `20240101120000_add_posts.sql`)
2. `task db.migrate` applies it to your local `data/sqlite.db`
3. Add or update queries in `db/queries/`
4. `task gen.db` regenerates type-safe Go code into `db/generated/sqlc/`;
   commit that output with the SQL changes.

Migrations also run on server startup when `DB_MIGRATE_ON_START=true` (set by
`task dev` and the Docker image; the binary defaults to false).

## Linting and checks

`task check` runs `task check.go` and `task check.web`: code generation, tests,
formatting, lint, compilation, type checking, and a web bundle build.
`task fix` applies formatting and lint fixes. The pre-push hook also runs
`task check`; if mise is not activated, use `mise exec -- git push` so the
hook has the tools on `PATH`.

The Go tests boot the real routes on a temporary SQLite database, so handlers,
templ rendering and sqlc queries are tested together. `cmd/serve/main_test.go`
is the pattern to copy for new routes. `task test` runs the suite on its own.

## What next

You may want to:

- **Add a hypermedia framework:** [htmx](https://htmx.org/),
  [Datastar](https://data-star.dev/), or [Alpine
  AJAX](https://alpine-ajax.js.org/) gives you dynamic UI without writing JS.
  All play nice with web components. See https://htmx.org/essays/alternatives/
  for more options.
- **Swap the database:** change the driver and connection string in
  `cmd/serve/main.go` and the goose dialect in `db/migrate.go` to use Postgres,
  MySQL, or another driver, then update the sqlc config at `./db/sqlc.yaml`
- **Switch to JSON logging:** replace `logging.NewHandler(...)` with
  `slog.NewJSONHandler(os.Stdout, ...)` in `cmd/serve/main.go` for
  production-ready JSON logs

## Project structure

```
.
├── AGENTS.md           agent guide
├── .golangci.yml       go lint config
│
├── bin                 build output, gitignored
│
├── cmd
│   └── serve           go entrypoint, routes and route tests
│
├── data                runtime sqlite data (gitignored inside)
│
├── Dockerfile          production container image
│
├── db                  migrations, queries, and committed sqlc output
│
├── files_embed.go      embeds web/static for production builds
│
├── files_noembed.go    serves web/static from disk in dev mode, noembed tag
│
├── .hooks              git hooks, symlinked by task init
│
├── lib                 shared go libraries
│
├── mise.toml           dev environment config
│
├── scripts
│   ├── dev-run.sh      dev server runner
│   └── rename.sh       project rename wizard
│
├── Taskfile.yml        taskfile with all tasks
│
├── tmp                 temp files/pidfiles, gitignored
│
└── web
    ├── assets          committed static assets (→ static/assets/)
    ├── build.ts        script to build web assets, outputs to web/static
    ├── lib             shared typescript libraries (→ static/bundle.js)
    ├── pages           templ pages (optional .ts → static/page-files/pages/)
    └── static          build artifacts (bundle.js, page-files/, tailwind.css), gitignored
```

## Who this is for

I've tried to keep the template nice to use for anybody, but I've mainly
optimized it for my own tools and workflows:

1. Neovim 0.12+ with my custom config
2. Being very CLI-first
3. UNIX first, I have no plans of supporting Windows. It may work out of the box
   anyways, I haven't tested.

## Examples

- I have created an AI chat harness at https://github.com/Napam/chatwego to dog-food
  backwego-template

- My own home page is based on backwego-template:
  https://github.com/Napam/naphat. Page itself is hosted at https://naphat.no

## License

[MIT](LICENSE)
