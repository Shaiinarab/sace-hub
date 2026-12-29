# Content audit — routes, links and accessibility (SACE Hub)

- **Repository:** `sace-hub`
- **Date:** 2026-12-25
- **Scope:** static output in `dist/` (90 HTML pages) generated from `cmd/export`; source templates in `internal/site/*.go`; outbound links in `README.md` and `docs/*.md`.
- **Method:** local parse of every `dist/**/*.html` page for internal `href="/..."` targets, `img[alt]`, `input` accessible names, `<title>` duplicates, and count strings. Outbound links checked by live HTTP GET (see `wants/answers/link-audit.md`).

## Summary

- **Internal routes:** 90 pages scanned; **0 broken internal links** (`href="/..."` all resolve to a file/index.html in `dist/`).
- **Images:** 0 `<img>` without `alt`.
- **Inputs:** 44 inputs without `aria-label`/`id`; 32 are quiz radios wrapped inside `<label>` (accessible name exists → OK). 12 are disabled checkboxes on `/docs/02-workshops/safety-checklist/` with no text label or `aria-label` → **fix**.
- **Titles:** 3 duplicate `<title>` pairs between `/programs/<x>/` and `/docs/workshops/<x>/` for IoT/embedded, cybersecurity, robotics → **fix** to avoid duplicate-content ambiguity.
- **Counts:** `/programs/` renders 22 path cards and the string ۲۲; home renders ۲۲ three times — consistent with the 22 cards. No stale ۱۸ count found in `README.md` or `internal/site/*.go`. Still recommend computing the number from `len(Paths)` instead of hardcoding.
- **Outbound links:** 24 URLs; 23 returned 200; 1 (`open.edu/openlearn`) returned 403 to automated request → OPEN.
- **Live sweep:** a full live sitemap sweep from this machine timed out (GitHub Pages/network slow); local dist check is complete, live check is OPEN.

## Prioritized fix table

| Priority | Finding | Where | Fix |
|---|---|---|---|
| P1 | 12 disabled checkboxes have no accessible name | `dist/docs/02-workshops/safety-checklist/` (source content in workshop safety checklist markdown; template in `internal/site/`) | Give each checkbox a visible `<label>` or `aria-label`, e.g. `aria-label="بند چک‌لیست"`. If they are read-only indicators, render them as a list or add text. |
| P1 | Duplicate `<title>` on program vs docs workshop pages | `internal/site` title generation for `/programs/iot-embedded/` vs `/docs/workshops/iot-embedded/` (same for cybersecurity, robotics) | Add a suffix such as "— برنامه" vs "— کارگاه" or use distinct H1s in `<title>`. |
| P2 | Path count hardcoded in Persian copy | `README.md` and home template in `internal/site/site.go` (hero/section notes "۲۲ مسیر") | Render from `len(Paths)` once so future path changes cannot drift. |
| P2 | `open.edu/openlearn` 403 to automated checks | `README.md` resources list | Verify in a browser; keep the link (not dead). |
| P3 | Live route sweep not completed | live `sitemap.xml` | Run a browser/CI link check (e.g. in `.github/workflows/`) with a longer timeout; record results in the next audit. |
| P3 | `docs/*.md` and `todo.md` completion claims | `docs/`, `todo.md` | Re-verify the 18-site `sace-*` Pages list and the Bootcraft archive state before repeating "all live" claims. |

## Checks that passed

- `npm run check` (content, manifest, workflow, Go stack) — PASS on 2026-12-25.
- `go test ./...` — PASS (`api`, `internal/site`).
- All 90 generated pages have exactly one `<h1>` on the sampled pages (`index`, `docs`, `programs`); no missing `alt`.

## OPEN

- **OPEN:** live status of every sitemap route (automated sweep timed out).
- **OPEN:** screen-reader verification (NVDA/VoiceOver) of the quiz form, filter chips and SVG ecosystem map on real devices.
- **OPEN:** Iran-side page load time on low bandwidth.
