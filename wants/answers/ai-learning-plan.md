# AI-assisted 4-week study plan — SACE Hub

- **Repository:** `sace-hub`
- **Date:** 2026-12-25
- **Source of policy:** `AI-LEARNING.md` (root). This plan turns that policy into four concrete weeks for a student using SACE Hub (`/`, `/programs/`, `/roadmap/`, `/quiz/`).
- **Running rule:** AI asks questions and critiques; the student writes the artifact and passes an AI-free check each week. Every artifact is public (repo, issue, gist or page).

## Week 1 — Choose a path and prove the starting point

- **Goal:** pick one learning path from `/programs/` with a reason, and map current knowledge.
- **Diagnostic (5 questions, done without AI):**
  1. Which path did you pick, and which stage in `/roadmap/` do you think matches you now?
  2. What can you already build from that path's stage 1 without notes?
  3. Name three tools the path requires; which are free and work offline?
  4. What is the one topic in that path you cannot explain yet?
  5. What public artifact will prove stage 1 finished?
- **Tasks:** take `/quiz/`, record the two or three suggested paths and reject or accept them with a written reason; read the path's stage table; write a 150-word "start note" with a private-prior-knowledge list.
- **Project:** publish the start note as a README or issue on the student's own repo, linking the chosen SACE Hub path.
- **Evidence:** diagnostic answers, start note link, chosen path URL.
- **AI role:** critic. Prompt: "Do not give the answer. Ask me one question at a time about why I chose this path, and tell me one gap in my start note."
- **AI-free check (10 min):** explain to a peer, without notes, why this path fits you and what stage 1 deliverable is.
- **Sources:** `AI-LEARNING.md`; https://edworkingpapers.com/sites/default/files/ai26-1598.pdf (2026, RCT warning on answer-first AI) — accessed 2026-12-25; https://www.oecd.org/content/dam/oecd/en/publications/reports/2026/06/empowering-learners-for-the-age-of-ai_2f8315e7/65cd27d4-en.pdf (OECD AILit, 2026) — accessed 2026-12-25; https://shaiinarab.github.io/sace-hub/quiz/ (live, accessed 2026-12-25).

## Week 2 — Small stage-1 artifact with AI as reviewer

- **Goal:** finish one small, public artifact from stage 1 of the chosen path.
- **Diagnostic (5 questions):**
  1. Which stage-1 requirement does this artifact satisfy?
  2. Which part did you build before asking AI?
  3. Which AI suggestion did you reject, and why?
  4. What did you verify with a test, a command or a primary source?
  5. Where is the public link?
- **Tasks:** 15 min unaided attempt, then one AI review round limited to three concrete defects, then fix and record the AI-use declaration (`AI-LEARNING.md` template).
- **Project:** one small working artifact (script, note, diagram or page) in a public repo.
- **Evidence:** commit history showing first unaided commit; AI-use declaration in the README; AI-free check result.
- **AI role:** reviewer. Prompt: "Find at most three real defects in this artifact. Do not rewrite it. Give hints, not code."
- **AI-free check (10 min):** demo the artifact and answer three follow-up questions without AI.
- **Sources:** `AI-LEARNING.md` four-step method; https://www.nature.com/articles/s41598-025-97652-6 (2025, structured AI tutor RCT, context-specific) — accessed 2026-12-25; https://developers.google.com/tech-writing/one (accessed 2026-12-25).

## Week 3 — Read primary documentation and produce a public explainer

- **Goal:** use one official source from the chosen path's resources and publish a short explainer.
- **Diagnostic (5 questions):**
  1. Which primary document did you read?
  2. What was its main claim in one sentence?
  3. Which term did you have to look up?
  4. What did AI get wrong or oversimplify about it?
  5. Who could review your explainer?
- **Tasks:** read the official doc, summarize in 200 words, ask AI to challenge the summary, verify each claim against the doc, publish.
- **Project:** a short post/README explainer with citation links and access dates.
- **Evidence:** explainer link; citation list with URLs and dates; list of claims AI could not verify.
- **AI role:** challenger. Prompt: "Check my summary only against the quoted document. List every claim not supported by the text."
- **AI-free check (10 min):** explain the topic aloud to a peer and answer two "why" questions.
- **Sources:** `AI-LEARNING.md` verification step; https://www.oecd.org/en/publications/oecd-digital-education-outlook-2026_062a7394-en/full-report/generative-ai-for-human-skill-development-and-assessment-implications-for-existing-practices-and-new-horizons_7812941f.html (OECD 2026) — accessed 2026-12-25; https://www.sciencedirect.com/science/article/pii/S0001691826015350 (2026 meta-analysis, raw vs adjusted effects) — accessed 2026-12-25.

## Week 4 — Assemble a portfolio page and run the micro-viva

- **Goal:** publish one evidence page that links the three weeks' artifacts and pass an AI-free micro-viva.
- **Diagnostic (5 questions):**
  1. Which artifact shows the most skill growth?
  2. Which artifact had the least AI involvement, and how do you know?
  3. What is still missing before stage 2?
  4. What will you redo without AI next week?
  5. Where is the evidence page?
- **Tasks:** assemble the page with an AI-use declaration per artifact, write a 100-word reflection, ask one peer to ask three questions, record answers.
- **Project:** one public portfolio/evidence page linked from the student's profile.
- **Evidence:** portfolio page link; AI-use declarations; peer question log.
- **AI role:** examiner. Prompt: "Act as a technical interviewer. Ask me one question at a time about my artifact and stop if my answer is unsupported."
- **AI-free check (10 min micro-viva):** answer three questions from a peer with the editor closed; if a topic cannot be explained, repeat week 2 for it.
- **Sources:** `AI-LEARNING.md` weekly assessment; https://www.cdio.org/sites/default/files/documents/2026-07/contribution_110_final_d1.pdf (CDIO 2026, AI-use declaration and oral defence; conference contribution) — accessed 2026-12-25; https://link.springer.com/article/10.1007/s10648-026-10224-6 (2026, cognitive offloading) — accessed 2026-12-25.

## OPEN

- **OPEN:** Iran-side access to each cited source and AI tool was not tested.
- **OPEN:** no local pilot has validated this plan's outcomes; a small voluntary cohort should test it first.
