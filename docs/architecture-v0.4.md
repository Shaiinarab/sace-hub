# SACE Hub v0.4: Architecture

## Design goals

- Keep Markdown files as the canonical source for curriculum, governance and programme content.
- Deliver a Persian-first, RTL-aware learning hub with a fast static-first experience.
- Keep independent course and roadmap repositories as their own sources of truth.
- Avoid accounts, student personal data, paid infrastructure and persistent learner tracking in the public hub.

## Active stack

| Layer | Implementation |
|---|---|
| Static generation | Go 1.27.5 (cmd/export, internal/site) |
| Local interactive server | Go (cmd/serve) |
| Server-enhanced search | htmx 4.0.2 and api/search.go |
| Browser enhancement | TypeScript 7.1.2 |
| Styling | Plain CSS, locally hosted Estedad variable fonts |
| Production hosting | GitHub Pages via GitHub Actions |
| Canonical content | Markdown in 00-governance/ through 08-communities/ |

The exporter creates the complete static site in dist/. GitHub Pages serves that output; it does not run Go handlers. The browser therefore filters the already-rendered catalogue with TypeScript. When the same site is run with cmd/serve, htmx can request filtered HTML from /api/search. This is progressive enhancement, not a runtime dependency for the published site.

htmx is vendored at the exact 4.0.2 release so the published site does not depend on a third-party CDN. The code uses htmx 4 event names and should retain explicit inheritance semantics when adding attributes to parent elements.

## Content and repository boundaries

- The nine numbered content groups are authored in Markdown and rendered into document routes.
- data/curriculum.json is the canonical graph for year placement, prerequisites, downstream tracks and expected outputs.
- Independent SACE course and roadmap repositories retain their own detailed syllabi and release cycles. The hub catalog links to them; it does not fork or duplicate their lesson content.
- wants/ contains research requests. Each request is answered in its declared target_path; its status and evidence are updated together.
- AI-LEARNING.md defines the learner-facing AI-use policy. AI should question, critique and test—not replace student work.

## Publishing and local development

Production publishing is GitHub Pages only. The workflow builds dist/, verifies required routes, and deploys the artifact. The old vercel.json and the unbuilt Next.js tree under app/ are legacy material; neither is part of the production path. Do not revive either path without a separate architecture decision and updated verification.

For local development:

```bash
go mod download
npm run check
npm run typecheck
npm run test:go
npm run build
npm run serve
```

The static export can also be previewed without the Go server:

```bash
python3 -m http.server 8080 --directory dist
```

## Quality gates

- Content inventory and manifest must match the tracked authored tree.
- Curriculum graph IDs, prerequisites, feeds and year placement must be internally consistent.
- TypeScript 7.1.2 typecheck must pass.
- Go tests and go vet must pass on Go 1.27.5.
- Export smoke tests must verify real routes and static assets.
- The GitHub Pages workflow must not publish unless all build and verification steps pass.

## Explicit non-goals

No user accounts, student records, registration database, payment processing, persistent progress tracking or public AI chatbot in this release.
