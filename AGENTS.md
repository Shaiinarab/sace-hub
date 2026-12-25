# Agent instructions — SACE Hub

## Identity and scope

SACE means Scientific Association of Computer Engineering. This is an independent student learning initiative; it is not an official representative of Zand Institute or another institution. Treat institutional support, venues, equipment, participant counts and partnerships as unconfirmed unless an explicit primary source establishes them.

## Source of truth

- Numbered directories `00-governance/` through `08-communities/`: canonical hub programme and operations content.
- `data/curriculum.json`: canonical learning-path graph and prerequisites.
- `cmd/export/`, `internal/site/`: Go static-site exporter.
- `cmd/serve/`, `api/`: local Go server and progressive search endpoint.
- `web/static/ts/`: browser enhancements compiled with TypeScript.
- `wants/README.md`, `wants/wants.json`: research-task protocol.
- Independent course and roadmap repositories: source of truth for detailed course content; do not copy their full syllabi into the hub.

## Supported stack

- Go 1.27.5 (module language version 1.27.0; toolchain pinned in go.mod).
- TypeScript 7.1.2, strict mode.
- htmx 4.0.2, vendored locally.
- Node.js 24 for build and content checks.
- GitHub Pages static output from `dist/`; local Go server is for local progressive search only.

Do not add React, Next.js, a remote font CDN, a second backend or a duplicate content source without a documented architecture decision. The old `app/` tree and `vercel.json` are legacy and are not the production path.

## Required verification

```bash
go mod download
npm run check
npm run typecheck
npm run test:go
npm run build
```

For changes affecting generated routes, inspect `dist/` and verify the corresponding route files. CI and Pages must use pinned major actions and the same build commands.

## UX and accessibility

- Persian-first RTL, with correct bidirectional isolation for URLs, code, identifiers and numbers.
- Prefer semantic HTML, keyboard-operable controls, visible focus, meaningful labels, useful empty states and reduced-motion support.
- Keep the static experience fully functional without JavaScript or server-side endpoints where practical.
- Do not use decorative dashboards, fake counters, invented social proof or generic AI-generated filler.
- Keep copy concise, concrete and audience-specific. Every course card should explain who it is for, prerequisites, learning outcomes, workload assumptions and a tangible project.
- Do not describe a diagnostic quiz as a standardized test or claim proficiency it cannot measure.

## Data and evidence

- Cite primary sources with URLs and access dates for changing technical or institutional claims.
- Distinguish verified facts, reasoned recommendations and OPEN items.
- Never invent learner data, outcomes, course completion rates, partner approval, prices or Iran access.
- For free/no-KYC resources, verify pricing and access separately; mark uncertain access from Iran as OPEN.
- Never commit secrets, credentials, personal learner data or private consent records.

## Wants workflow

Before working on a wants item, read this file, `README.md`, `AI-LEARNING.md` and `wants/README.md`. Work on one item at a time:
1. Claim an open item by setting `status=claimed` and `claimed_by`.
2. Research using primary sources; include checked dates and explicit OPEN notes for unverified access.
3. Write only to the item's exact `target_path`.
4. Update `wants/wants.json` with `status=filled`, `filled_by`, `filled_at` and evidence URLs only after acceptance criteria are met.
5. Update `wants/README.md` so its task table matches the JSON state.

Research-only tasks must not change product code. If evidence is insufficient, leave the item claimed or open and explain the gap rather than marking it filled.
