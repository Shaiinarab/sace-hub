# Deployment

## Production: GitHub Pages

GitHub Pages is the only supported production deployment target for this repository.

The workflow in .github/workflows/pages.yml:

1. Checks out the repository.
2. Installs Go 1.27.5 and Node.js 24.
3. Runs the content and manifest checks.
4. Type-checks with TypeScript 7.1.2.
5. Builds the browser assets and exports the site with the Pages base path.
6. Verifies required routes and assets.
7. Uploads and deploys the Pages artifact.

Repository setting: **Settings → Pages → Build and deployment → GitHub Actions**.

The static site does not execute Go on GitHub Pages. Search remains usable through the TypeScript client-side filter. The Go /api/search handler is available only when running the local server.

## Local build

Requirements: Go 1.27.5 and Node.js 24.

```bash
go mod download
npm run check
npm run typecheck
npm run test:go
npm run build
npm run serve
```

To preview the exported static files without the Go server:

```bash
python3 -m http.server 8080 --directory dist
```

To simulate the GitHub Pages repository path:

```bash
go run ./cmd/export -out dist -base-path /sace-hub -site-url https://shaiinarab.github.io/sace-hub
```

## Legacy deployment files

vercel.json is retained as historical configuration and is not part of the supported release path. The legacy Next.js tree under app/ is also not built by the active pipeline. Neither should be described as a production target or edited as if it were the active application without a separately reviewed architecture change.
