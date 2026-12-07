# GigFlow

GigFlow is a Go and Fiber website for discovering independent creative and
technical services. Its visual identity is built around a neon-lit, Lagos-rooted
creative scene: bold type, a dark interface, and electric lime, violet, and
coral accents.

The current release is a server-rendered showcase with a small in-memory offer
catalog. It is not yet a booking, payment, account, or messaging platform.

## What’s here

- Responsive landing page with service listings, freelancer profiles, project
  steps, FAQs, and clear starting prices.
- Server-rendered HTML templates using Go’s `html/template` integration.
- Self-hosted CSS and JavaScript; the page does not depend on third-party
  styling or icon CDNs.
- Mobile navigation, keyboard focus states, reduced-motion support, and a
  `/health` endpoint.
- A page-handler test that checks the rendered offer catalog.

## Requirements

- Go 1.22.2 or newer.
- PowerShell on Windows, or a terminal with equivalent file-copy commands.

## Run locally

From the repository root in PowerShell:

```powershell
Copy-Item .\jakes.env .\.env
go mod download
go run .\cmd\api
```

Then open:

- Website: <http://localhost:3000>
- Health check: <http://localhost:3000/health>

The server reads `.env` when present. Existing process environment variables
take precedence over values loaded from that file. If `.env` is absent, the
application uses the defaults below.

## Deploy to Fly.io

The repository includes a multi-stage `Dockerfile` and a `fly.toml`. The
container runs the app as a non-root user, includes the templates and static
assets, and runs `go test ./...` before building the production binary. Fly.io
routes HTTPS traffic to the app on port `8080` and checks `/health`.

1. Install `flyctl` from the [Fly.io installation guide](https://fly.io/docs/flyctl/install/),
   then authenticate with `fly auth login`.
2. Check that the app name in `fly.toml` is available. If it is not, replace
   `gigflow-jakes010` with a globally unique Fly app name.
3. From the repository root, create the Fly app and deploy:

   ```powershell
   fly launch --no-deploy
   fly deploy
   ```

4. Verify the deployment:

   ```powershell
   fly status
   fly checks list
   fly logs
   ```

Fly sets `PORT` to `8080` through the app configuration. Do not copy
`jakes.env` into the production image; production settings belong in Fly
configuration or Fly secrets. No application secrets are currently required.
The catalog is in memory, so listing changes made at runtime do not persist
across machine restarts.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `APP_NAME` | `GigFlow` | Application name shown in server logs and Fiber metadata. |
| `APP_ENV` | `development` | Runtime environment. In `production`, Fiber’s startup banner is disabled. |
| `PORT` | `3000` | Local HTTP listen port. |

Keep local secrets and overrides in `.env`; `.env` is excluded by `.gitignore`.
Do not commit credentials or production secrets.

## Development checks

Run the test suite and static analyzer from the repository root:

```powershell
go test ./...
go vet ./...
```

Format Go changes before submitting them:

```powershell
gofmt -w .\cmd\api\main.go .\internal\config\config.go .\internal\config\config_test.go .\internal\handler\page_handler.go .\internal\handler\page_handler_test.go .\internal\model\gig.go
```

## Project layout

```text
.dockerignore                   Excludes local and secret files from image builds
Dockerfile                      Multi-stage, non-root production image build
fly.toml                        Fly.io service, port, HTTPS, and health-check config
cmd/
  api/
    main.go                    Application setup and HTTP routes
internal/
  config/
    config.go                  Environment-backed configuration
  handler/
    page_handler.go            Home page and demo offer data
    page_handler_test.go       Rendered-page regression test
  model/
    gig.go                     Service offer model
web/
  templates/
    index.html                 Server-rendered home page
  static/
    css/
      site.css                 Responsive site styles
    js/
      site.js                  Navigation and FAQ behavior
jakes.env                      Safe local development defaults
```

## Routes and page assets

| Route | Description |
| --- | --- |
| `GET /` | Renders the home page and current service listings. |
| `GET /health` | Returns `{"status":"ok"}` when the process is responding. |
| `/static/*` | Serves files from `web/static/`. |

## Updating the offer catalog

The initial catalog is deliberately small and lives in
[`internal/handler/page_handler.go`](internal/handler/page_handler.go). Each
offer is an `internal/model.Gig` with an ID, title, description, starting price,
currency, freelancer, and category. The service and freelancer sections are
rendered from this same list so profile content stays in sync with the offers.

The current in-memory list resets whenever the server restarts. Connect a
database or another approved content source before treating the catalog as
production-managed data.

## Current product boundaries

The page can introduce services and explain how a project might begin, but the
repository does not currently include:

- Freelancer accounts, booking, chat, or project-management workflows.
- Payment processing, escrow, or marketplace guarantees.
- A contact form or newsletter subscription service.
- Published customer testimonials, case studies, or approved legal policies.

Add these only when the corresponding business process, contact details,
customer permissions, and integrations are available. The website avoids
presenting these unimplemented capabilities as live features.
