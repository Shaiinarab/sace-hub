# Wants — open research and content tasks for `sace-hub`

Any AI assistant with web/search/code connections can fill these. Students and humans can also fill them.

## Contract
- Do not edit product code for a research item. Write the answer to the exact `target_path` listed in `wants.json` (usually `wants/answers/<id>.md`).
- Read `AGENTS.md`, `README.md` and `AI-LEARNING.md` first. Follow their boundaries.
- Cite primary sources with URL and access date. Do not invent links, numbers, people, dates or references. If a fact cannot be verified, write `OPEN:` and say what evidence is needed.
- Keep answers short and structured. Use the acceptance list of the item as a checklist.
- One item per answer file. After writing, update `wants/wants.json`: set `status` to `filled`, add `filled_by` (model/tool), `filled_at` (YYYY-MM-DD) and `evidence` (list of URLs).
- To claim an item first, set `status` to `claimed` and `claimed_by`. Do not work on an item already `filled`.
- Boundaries: no secrets or tokens, no live security attacks, no paid or KYC-only services for learners in Iran, no fabricated student data.

## Items
| id | type | priority | status | title | target |
|---|---|---|---|---|---|
| `deep-research-2026` | deep-research | high | filled | [Deep research: SACE Learning Hub in 2026](answers/deep-research-2026.md) | `wants/answers/deep-research-2026.md` |
| `ai-learning-plan` | ai-learning | high | filled | Turn AI-LEARNING.md into a 4-week AI-assisted study plan for SACE Learning Hub | `wants/answers/ai-learning-plan.md` |
| `link-audit` | content-audit | medium | filled | Link audit for SACE Learning Hub (https://shaiinarab.github.io/sace-hub/) | `wants/answers/link-audit.md` |
| `ask-deep-research-ai-era-learning-community-hub-design` | deep-research | high | filled | Deep research: AI-era learning community hub design | `wants/answers/ask-deep-research-ai-era-learning-community-hub-design.md` |
| `ask-content-audit-routes-links-and-accessibility` | content-audit | medium | filled | Content audit: routes, links and accessibility | `wants/answers/ask-content-audit-routes-links-and-accessibility.md` |

## Completed answers

- [Deep research: SACE Learning Hub in 2026](answers/deep-research-2026.md) — free learning resources, current toolchain changes, Iran-access caveats, portfolio criteria and AI-assisted study methods. Checked 2026-12-25.
- [AI-assisted 4-week study plan](answers/ai-learning-plan.md) — turns `AI-LEARNING.md` into four concrete weeks with an AI-free check each week. Checked 2026-12-25.
- [Link audit](answers/link-audit.md) — 24 outbound URLs checked live; 23 returned 200, 1 returned 403 and is marked OPEN. Checked 2026-12-25.
- [Deep research: AI-era learning community hub design](answers/ask-deep-research-ai-era-learning-community-hub-design.md) — mentoring, portfolio evidence, low-bandwidth Persian web, privacy and outcome metrics, each claim sourced or marked OPEN. Checked 2026-12-25.
- [Content audit: routes, links and accessibility](answers/ask-content-audit-routes-links-and-accessibility.md) — 90 rendered pages scanned for broken internal links, missing labels and duplicate titles; prioritized fix table. Checked 2026-12-25.

## Schema
`wants.json` uses schema `sace-wants-v1`. Fields per item: `id`, `type`, `priority`, `status`, `title`, `question`, `target_path`, `format`, `acceptance`, `sources_required`, `filled_by`, `filled_at`, `evidence`.
