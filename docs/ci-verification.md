# CI verification

The repository has two workflows with different responsibilities:

- .github/workflows/ci.yml runs on pull requests and non-main pushes. It checks the content inventory, TypeScript, Go tests, go vet, and a local static export.
- .github/workflows/pages.yml runs on pushes to main and manual dispatch. It performs the production build, checks required routes and assets, then deploys the Pages artifact.

## Pinned toolchain

- Go: 1.27.5
- Node.js: 24
- TypeScript: 7.1.2
- htmx: 4.0.2 (vendored; no CDN runtime dependency)

The Go module declares the Go 1.27 language version and pins the 1.27.5 toolchain. The TypeScript version is pinned in the npm scripts so CI and local builds use the same compiler.

## Required checks

```bash
npm run check
npm run typecheck
npm run test:go
npm run build
```

The Pages workflow additionally verifies the generated homepage, programme catalogue, quiz, data/SQL programme, roadmap pages, bootcamp catalogue, terminal compatibility route, documentation, sitemap, robots file, JavaScript bundle, emblem and TechnoFan document route.

## Manifest integrity

manifest.json is an inventory of authored repository files, not generated output. When files are added or removed, update its file list and file_count_excluding_manifest in the same change. The content check intentionally excludes vendor/, dist/ and generated browser JavaScript.
