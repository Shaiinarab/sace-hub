# Deep research — AI-era learning community hub design

- **Repository:** `sace-hub`
- **Date:** 2026-12-25
- **Scope:** events, alumni mentoring, portfolio showcases, low-bandwidth Persian web, privacy, and outcome metrics for a student-run computer-engineering hub (SACE).
- **Rule:** every factual claim cites a source with URL and date, or is marked OPEN.

## Executive findings

1. **Mentoring works when it is structured.** 2026 guidance on collegiate mentoring says informal, loosely structured programmes fail; integration with community/career content and clear expectations are what work. Source: https://gravyty.com/blog/college-mentorship-program-best-practices (accessed 2026-12-25).
2. **Dose matters.** A 2025 study reported that four or more mentoring sessions were associated with lower dropout and better academic performance, while very limited contact produced smaller effects. Do not treat a single introduction as a programme. Source: https://www.higher-education-marketing.com/blog/alumni-student-mentoring (accessed 2026-12-25).
3. **Alumni mentoring should be framed honestly.** Sources warn mentoring is not a guaranteed route to employment or retention; outcomes depend on relationship quality, design, frequency and student needs. Source: same as (2).
4. **Portfolio evidence beats attendance.** 2026 assessment guidance (CDIO contribution; OECD Digital Education Outlook 2026) recommends AI-use declarations, oral defence and process evidence. Source: https://www.cdio.org/sites/default/files/documents/2026-07/contribution_110_final_d1.pdf and https://www.oecd.org/en/publications/oecd-digital-education-outlook-2026_062a7394-en/full-report/generative-ai-for-human-skill-development-and-assessment-implications-for-existing-practices-and-new-horizons_7812941f.html (accessed 2026-12-25).
5. **Low-bandwidth Persian web:** static pages, system/local fonts with `font-display: swap`, progressive enhancement (htmx optional), and no account requirement are the reliable design; the current Go exporter + htmx + TS setup matches this. Native browser MathML removes the need for image-based math. Source: https://www.disabilityworld.org/articles/math-accessibility-mathml-mathjax (accessed 2026-12-25).
6. **Privacy:** no signup/login, no personal data in the public repo, localStorage only for progress, and explicit consent for images/audio are the right baseline. The repo's `05-operations/privacy-and-ai.md` and `03-podcast/consent-review-checklist.md` already reflect this.

## Evidence table

| Claim | Source | URL | Accessed | Note |
|---|---|---|---|---|
| Structured mentoring beats informal programmes | Gravyty, 2026 | https://gravyty.com/blog/college-mentorship-program-best-practices | 2026-12-25 | Vendor blog; direction consistent with other sources, not a peer-reviewed study |
| ≥4 mentoring sessions associated with better outcomes | Higher Education Marketing guide, 2026 | https://www.higher-education-marketing.com/blog/alumni-student-mentoring | 2026-12-25 | Summarises 2025 studies; verify primary papers before quoting numbers |
| Mentoring is not a guaranteed employment route | Same | same | 2026-12-25 | Direct caution |
| AI-use declaration + oral defence as assessment | CDIO 2026 contribution | https://www.cdio.org/sites/default/files/documents/2026-07/contribution_110_final_d1.pdf | 2026-12-25 | Conference contribution, not a standard; returned TLS timeout to automated check |
| GenAI skill-development and assessment outlook | OECD Digital Education Outlook 2026 | https://www.oecd.org/en/publications/oecd-digital-education-outlook-2026_062a7394-en/full-report/generative-ai-for-human-skill-development-and-assessment-implications-for-existing-practices-and-new-horizons_7812941f.html | 2026-12-25 | 403 to automated check; verify in browser |
| Mixed evidence on AI tutoring | EdWorkingPaper 26-1598 (2026); Scientific Reports (2025) | https://edworkingpapers.com/sites/default/files/ai26-1598.pdf ; https://www.nature.com/articles/s41598-025-97652-6 | 2026-12-25 | Already cited in `AI-LEARNING.md` |
| Native MathML now viable for accessible math | Disability World overview, 2026 | https://www.disabilityworld.org/articles/math-accessibility-mathml-mathjax | 2026-12-25 | Secondary overview |

## Proposals tied to this repo

1. **Events → showcase pipeline** (`02-workshops/`, `bootcamp/`): require every event page to end with one "public showcase artifact" slot (repo, post, video or diagram) and a date. The Hub's event pages then measure outcomes, not signups. Cite `02-workshops/README.md` and `internal/site/bootcamps.go`.
2. **Alumni mentoring, low-load format** (`04-alumni-mentoring/program.md`): design a 4-session minimum over a term, group-based (1 mentor : 3–5 students), with a simple intake form that collects no sensitive data. Add a line that mentoring is not a job guarantee.
3. **Portfolio showcase page** (`/portfolio/` or a section in `/programs/`): a static list of student artifacts submitted by PR, each with an AI-use declaration and an AI-free explanation link (per `AI-LEARNING.md`). No personal data beyond a chosen alias.
4. **Low-bandwidth checklist** (`docs/deployment.md`, `web/static/`): document budgets — HTML-only page usable without JS, fonts self-hosted with fallback, images as WebP, page weight target. Add a CI check on `dist/` total size per page.
5. **Outcome metrics** (`05-operations/metrics-and-budget.md`): track (a) number of public artifacts per term, (b) number of artifacts reviewed by a peer, (c) mentor sessions held per pair, (d) event → artifact conversion. Avoid vanity counts like page views; state that no student-identifying data is stored.
6. **Privacy & AI** (`05-operations/privacy-and-ai.md`, `03-podcast/consent-review-checklist.md`): add a one-line "AI-use declaration required for showcase entries" and a "no image/voice without written consent" reminder.

## Metrics that honestly prove student outcomes

- **Artifact completion rate** per path/term (public link exists and passes a basic check).
- **Review coverage** (share of artifacts with a peer or mentor review comment).
- **Mentoring dose** (share of pairs with ≥4 sessions) — tied to the 2025 finding; do not claim dropout effects from this small programme.
- **AI-free check pass rate** (student can explain the artifact aloud).
- **OPEN:** no local baseline exists yet for any of these; collect one term of anonymous counts before claiming improvement.

## OPEN

- **OPEN:** primary peer-reviewed papers behind the 2025 mentoring-frequency claims were not read here; read them before quoting numbers.
- **OPEN:** Iran-side accessibility and mobile performance of the live Hub were not tested.
- **OPEN:** no local pilot data exists for showcase or mentoring outcomes.

## Sources

1. https://gravyty.com/blog/college-mentorship-program-best-practices — accessed 2026-12-25
2. https://www.higher-education-marketing.com/blog/alumni-student-mentoring — accessed 2026-12-25
3. https://www.cdio.org/sites/default/files/documents/2026-07/contribution_110_final_d1.pdf — accessed 2026-12-25 (TLS timeout to automated check)
4. https://www.oecd.org/en/publications/oecd-digital-education-outlook-2026_062a7394-en/full-report/generative-ai-for-human-skill-development-and-assessment-implications-for-existing-practices-and-new-horizons_7812941f.html — accessed 2026-12-25 (403 to automated check)
5. https://edworkingpapers.com/sites/default/files/ai26-1598.pdf — accessed 2026-12-25
6. https://www.nature.com/articles/s41598-025-97652-6 — accessed 2026-12-25 (503 to automated check)
7. https://www.disabilityworld.org/articles/math-accessibility-mathml-mathjax — accessed 2026-12-25
