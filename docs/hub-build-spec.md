# SACE Hub: build specification

This document describes the active Go-based implementation. The former Next.js implementation is retained in the repository as legacy material and is not part of the build or deployment path.

## Current acceptance criteria

1. Go 1.27.5 exports a Persian-first static site from the Markdown content groups.
2. All catalogue tracks are discoverable from the homepage and programme index; the curriculum graph is validated against the catalogue.
3. Markdown documents in the nine numbered content groups have generated reading pages.
4. GitHub Pages subpath deployment is supported through the configured base path.
5. TypeScript 7.1.2 validates and emits browser enhancements.
6. htmx 4.0.2 enhances search when the Go server is running; the published static site remains functional through client-side filtering.
7. Independent course and roadmap repositories remain the sources of truth for their detailed curricula.
8. Proposed, active and unverified programmes are distinguished; no page implies institutional approval or an unconfirmed partnership.
9. Public pages do not collect student personal data or require paid services.

## Verification

```bash
npm run check
npm run typecheck
npm run test:go
npm run build
```

## Non-goals

No user accounts, registration database, member records, payments, persistent learner tracking or server-side user profiles.
