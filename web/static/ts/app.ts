// SACE hub client script. One file, no framework, no network beyond htmx.
//
// What it drives:
//   1. Path search. With cmd/serve htmx swaps results from /api/search; on
//      GitHub Pages that route 404s, so the first failed request permanently
//      downgrades to filtering the cards already in the page.
//   2. Level/category chips (paths) and the document library filter.
//   3. Bootcamp type filter.
//   4. The pathfinder quiz — all of its data comes from #quiz-data JSON built
//      by Go from the same Paths table as the catalog.
//   5. "/" focuses the first search box, Escape clears it.
//
// htmx 4.x event names: htmx:before:request / htmx:after:request, with failures
// reported via htmx:error and htmx:response:error.

const FA_DIGITS = "۰۱۲۳۴۵۶۷۸۹";
function fa(n: number): string {
  return String(n).replace(/\d/g, (d) => FA_DIGITS[Number(d)]);
}

// Persian text typed on different keyboards differs in ي/ی and ك/ک, and ZWNJ
// is invisible. Normalising both sides makes search forgiving without fuzzy
// matching that returns unrelated cards.
function norm(value: string): string {
  return value
    .toLocaleLowerCase()
    .replace(/[يى]/g, "ی")
    .replace(/ك/g, "ک")
    .replace(/\u200c/g, "")
    .replace(/[\u200e\u200f\u202a-\u202e]/g, "")
    .trim();
}

function textMatches(haystack: string, needle: string): boolean {
  if (!needle) return true;
  const h = norm(haystack);
  const n = norm(needle);
  if (h.includes(n)) return true;
  // Also compare without spaces so "بوت کمپ" finds "بوت‌کمپ" and vice versa.
  return h.replace(/\s+/g, "").includes(n.replace(/\s+/g, ""));
}

/* -------------------------------------------------------------------------- */
/* Path search + chips                                                        */
/* -------------------------------------------------------------------------- */

const form = document.querySelector<HTMLFormElement>("form[data-search-form]");
const input = document.querySelector<HTMLInputElement>("#path-search");
const results = document.querySelector<HTMLElement>("#path-results");
const pathCount = document.querySelector<HTMLElement>("#path-count");
const clearPath = document.querySelector<HTMLButtonElement>("[data-search-clear]");

let serverSearch = Boolean(form && results);
const activeFilter: Record<string, string> = { band: "all", cat: "all" };
// Captured once: if htmx ever replaces #path-results with a partial, switching
// to client filtering restores the complete initial list instead of filtering
// only what the server sent back.
const fullCardHTML = results ? results.innerHTML : "";
const totalPaths = results ? results.querySelectorAll("[data-path-card]").length : 0;

function syncPathCount(visible: number, total: number): void {
  if (pathCount) pathCount.textContent = `${fa(visible)} مسیر از ${fa(total)} مسیر`;
  if (clearPath) clearPath.hidden = !(input && input.value.trim() !== "");
}

function pathEmptyState(show: boolean): void {
  if (!results) return;
  const serverEmpty = results.querySelector(".empty") !== null;
  let node = document.querySelector<HTMLElement>("#path-empty");
  if (!node) {
    node = document.createElement("p");
    node.id = "path-empty";
    node.className = "empty";
    node.textContent = "نتیجه‌ای پیدا نشد. عبارت دیگری را امتحان کنید.";
    results.after(node);
  }
  // The server response already carries its own `.empty` paragraph.
  node.hidden = !show || serverEmpty;
}

function filterLocally(query: string): void {
  if (!results) return;
  const cards = Array.from(results.querySelectorAll<HTMLElement>("[data-path-card]"));
  let visible = 0;
  for (const card of cards) {
    const textOk = textMatches(card.textContent ?? "", query);
    const bandOk = activeFilter.band === "all" || card.dataset.band === activeFilter.band;
    const catOk = activeFilter.cat === "all" || card.dataset.cat === activeFilter.cat;
    const matches = textOk && bandOk && catOk;
    card.hidden = !matches;
    if (matches) visible += 1;
  }
  const anyFilter = query.trim() !== "" || activeFilter.band !== "all" || activeFilter.cat !== "all";
  pathEmptyState(anyFilter && visible === 0);
  syncPathCount(visible, totalPaths || cards.length);
}

function fallBack(reason: string): void {
  if (!serverSearch) return;
  serverSearch = false;
  console.info(`[sace] /api/search unavailable (${reason}); filtering on the client.`);
  filterLocally(input?.value ?? "");
}

function switchToClientFiltering(): void {
  if (!serverSearch || !results) return;
  serverSearch = false;
  results.innerHTML = fullCardHTML;
}

if (form) {
  form.addEventListener("htmx:before:request", (event) => {
    if (!serverSearch) event.preventDefault();
  });
  form.addEventListener("submit", (event) => {
    if (serverSearch) return;
    event.preventDefault();
    filterLocally(input?.value ?? "");
  });
  document.body.addEventListener("htmx:after:request", (event) => {
    const detail = (event as CustomEvent<{ failed?: boolean }>).detail;
    if (detail?.failed) {
      fallBack("htmx:after:request");
      return;
    }
  });
  // Count server-swapped results from the DOM rather than the request event:
  // htmx:after:request fires around the swap, so the event payload can still
  // describe the previous list.
  if (results) {
    new MutationObserver(() => {
      // Client-side chip filtering rewrites innerHTML from the saved copy; that
      // is not a server response, so leave its count to filterLocally().
      if (!serverSearch) return;
      const n = results.querySelectorAll("[data-path-card]:not([hidden])").length;
      syncPathCount(n, totalPaths || n);
      pathEmptyState(n === 0 && (input?.value.trim() ?? "") !== "");
    }).observe(results, { childList: true });
  }
  for (const name of ["htmx:error", "htmx:response:error"]) {
    document.body.addEventListener(name, () => fallBack(name));
  }
}

input?.addEventListener("input", () => {
  if (clearPath) clearPath.hidden = input.value === "";
  if (!serverSearch) filterLocally(input.value);
});
function resetSearch(): void {
  if (!input) return;
  input.value = "";
  if (clearPath) clearPath.hidden = true;
  if (serverSearch) {
    // htmx listens for `input` on the form; a programmatic reset does not
    // fire it on its own, so ask the server for the unfiltered list.
    input.dispatchEvent(new Event("input", { bubbles: true }));
  } else {
    filterLocally("");
  }
}
input?.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && input.value !== "") {
    event.preventDefault();
    resetSearch();
  }
});
clearPath?.addEventListener("click", () => {
  if (!input) return;
  resetSearch();
  input.focus();
});

for (const chip of document.querySelectorAll<HTMLButtonElement>(".chip[data-filter-group]")) {
  chip.addEventListener("click", () => {
    const group = chip.dataset.filterGroup;
    const value = chip.dataset.filterValue;
    if (!group || !value) return;
    activeFilter[group] = value;
    for (const sibling of document.querySelectorAll<HTMLButtonElement>(`.chip[data-filter-group="${group}"]`)) {
      sibling.setAttribute("aria-pressed", String(sibling === chip));
    }
    switchToClientFiltering();
    filterLocally(input?.value ?? "");
  });
}

/* -------------------------------------------------------------------------- */
/* Document library filter                                                    */
/* -------------------------------------------------------------------------- */

const docSearch = document.querySelector<HTMLInputElement>("#doc-search");
const docCount = document.querySelector<HTMLElement>("#doc-count");
const docEmpty = document.querySelector<HTMLElement>("#doc-empty");
const docClear = document.querySelector<HTMLButtonElement>("[data-doc-clear]");
let docGroup = "all";

function filterDocs(): void {
  const cards = Array.from(document.querySelectorAll<HTMLElement>("[data-doc-card]"));
  if (cards.length === 0) return;
  const query = docSearch?.value ?? "";
  let visible = 0;
  const visibleByGroup = new Map<string, number>();
  for (const card of cards) {
    const group = card.dataset.group ?? "";
    const textOk = textMatches(`${card.dataset.search ?? ""} ${card.textContent ?? ""}`, query);
    const groupOk = docGroup === "all" || group === docGroup;
    const matches = textOk && groupOk;
    card.hidden = !matches;
    if (matches) {
      visible += 1;
      visibleByGroup.set(group, (visibleByGroup.get(group) ?? 0) + 1);
    }
  }
  for (const section of document.querySelectorAll<HTMLElement>("[data-doc-group-section]")) {
    const g = section.dataset.docGroupSection ?? "";
    section.hidden = (visibleByGroup.get(g) ?? 0) === 0;
  }
  if (docEmpty) docEmpty.hidden = visible !== 0;
  if (docClear) docClear.hidden = !(docSearch && docSearch.value.trim() !== "");
  if (docCount) {
    const groups = document.querySelectorAll<HTMLElement>("[data-doc-group-section]:not([hidden])").length;
    docCount.textContent = `${fa(visible)} سند در ${fa(groups)} گروه`;
  }
}

for (const chip of document.querySelectorAll<HTMLButtonElement>("[data-doc-group]")) {
  chip.addEventListener("click", () => {
    docGroup = chip.dataset.docGroup ?? "all";
    for (const sibling of document.querySelectorAll<HTMLButtonElement>("[data-doc-group]")) {
      sibling.setAttribute("aria-pressed", String(sibling === chip));
    }
    filterDocs();
  });
}
docSearch?.addEventListener("input", filterDocs);
docSearch?.addEventListener("keydown", (event) => {
  if (event.key === "Escape" && docSearch.value !== "") {
    event.preventDefault();
    docSearch.value = "";
    filterDocs();
  }
});
docClear?.addEventListener("click", () => {
  if (!docSearch) return;
  docSearch.value = "";
  filterDocs();
  docSearch.focus();
});

/* -------------------------------------------------------------------------- */
/* Bootcamp type filter                                                       */
/* -------------------------------------------------------------------------- */

const bcChips = document.querySelectorAll<HTMLButtonElement>("[data-bc-kind]");
const bcCount = document.querySelector<HTMLElement>("#bc-count");
const bcEmpty = document.querySelector<HTMLElement>("#bc-empty");

function filterBootcamps(kind: string): void {
  const cards = Array.from(document.querySelectorAll<HTMLElement>("[data-bootcamp]"));
  if (cards.length === 0) return;
  let visible = 0;
  for (const card of cards) {
    const tokens = (card.dataset.kind ?? "").split("·").map((s) => s.trim());
    const matches = kind === "all" || tokens.includes(kind);
    card.hidden = !matches;
    if (matches) visible += 1;
  }
  for (const grid of document.querySelectorAll<HTMLElement>("[data-bc-grid]")) {
    const anyVisible = Array.from(grid.querySelectorAll<HTMLElement>("[data-bootcamp]")).some((c) => !c.hidden);
    grid.hidden = !anyVisible;
    const head = grid.previousElementSibling as HTMLElement | null;
    const note = (head?.previousElementSibling as HTMLElement | null) ?? null;
    if (head?.classList.contains("bc-note")) head.hidden = !anyVisible;
    if (note?.classList.contains("bc-head")) note.hidden = !anyVisible;
  }
  if (bcEmpty) bcEmpty.hidden = visible !== 0;
  if (bcCount) bcCount.textContent = `${fa(visible)} بوت‌کمپ از ${fa(cards.length)} بوت‌کمپ`;
}

for (const chip of bcChips) {
  chip.addEventListener("click", () => {
    const kind = chip.dataset.bcKind ?? "all";
    for (const sibling of bcChips) sibling.setAttribute("aria-pressed", String(sibling === chip));
    filterBootcamps(kind);
  });
}

/* -------------------------------------------------------------------------- */
/* "/" shortcut — focus the search box on the page                            */
/* -------------------------------------------------------------------------- */

document.addEventListener("keydown", (event) => {
  if (event.key !== "/" || event.ctrlKey || event.metaKey || event.altKey) return;
  const target = event.target as HTMLElement | null;
  if (target && (target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.tagName === "SELECT" || target.isContentEditable)) return;
  const box = document.querySelector<HTMLInputElement>("#path-search, #doc-search");
  if (!box) return;
  event.preventDefault();
  box.focus();
  box.select();
});

/* -------------------------------------------------------------------------- */
/* Pathfinder quiz                                                            */
/* -------------------------------------------------------------------------- */

interface QuizOption {
  label: string;
  cat?: string;
  band?: string;
}

interface QuizQuestion {
  id: string;
  legend: string;
  options: QuizOption[];
}

interface QuizPath {
  slug: string;
  code: string;
  title: string;
  band: string;
  bandFa: string;
  cat: string;
  href: string;
}

interface QuizData {
  questions: QuizQuestion[];
  pools: Record<string, string[]>;
  paths: Record<string, QuizPath>;
  catLabel: Record<string, string>;
  catOrder: string[];
  catalog: string;
  total: number;
}

const quizForm = document.querySelector<HTMLFormElement>("#quiz-form");
const quizDataEl = document.getElementById("quiz-data");
const quizResult = document.querySelector<HTMLElement>("#quiz-result");
const quizProgress = document.querySelector<HTMLElement>("#quiz-progress");

let quiz: QuizData | null = null;
if (quizDataEl) {
  try {
    quiz = JSON.parse(quizDataEl.textContent ?? "") as QuizData;
  } catch (error) {
    console.error("[sace] quiz data is not valid JSON", error);
  }
}

const BAND_SCORE: Record<string, number> = { beginner: 0, mid: 1, advanced: 2 };
const BAND_FA: Record<string, string> = { beginner: "مبتدی", mid: "میانی", advanced: "پیشرفته" };

function updateQuizProgress(): void {
  if (!quiz || !quizForm || !quizProgress) return;
  let answered = 0;
  for (const q of quiz.questions) {
    if (quizForm.querySelector(`input[name="${q.id}"]:checked`)) answered += 1;
  }
  quizProgress.textContent = `${fa(answered)} از ${fa(quiz.questions.length)} پاسخ`;
}

function bandCompatible(pathBand: string, target: string, strict: boolean): boolean {
  if (pathBand === target || pathBand === "all-levels") return true;
  if (!strict) return true;
  if (target === "mid") return pathBand === "beginner" || pathBand === "advanced";
  if (target === "advanced") return pathBand === "mid";
  // A beginner should only ever be pointed at beginner / all-levels paths
  // unless no such path exists at all (then strict=false handles it).
  return false;
}

function pickPaths(data: QuizData, target: string, cats: string[]): QuizPath[] {
  const picks: QuizPath[] = [];
  const tryCategory = (cat: string, strict: boolean): void => {
    for (const slug of data.pools[cat] ?? []) {
      const p = data.paths[slug];
      if (!p || picks.some((x) => x.slug === p.slug)) continue;
      if (!bandCompatible(p.band, target, strict)) continue;
      picks.push(p);
      return;
    }
  };
  for (const cat of cats) {
    if (picks.length >= 2) break;
    tryCategory(cat, true);
  }
  for (const cat of data.catOrder) {
    if (picks.length >= 2) break;
    tryCategory(cat, true);
  }
  for (const cat of cats) {
    if (picks.length >= 2) break;
    tryCategory(cat, false);
  }
  for (const cat of data.catOrder) {
    if (picks.length >= 2) break;
    tryCategory(cat, false);
  }
  return picks;
}

function el(tag: string, className: string, text?: string): HTMLElement {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function renderQuizResult(data: QuizData, band: string, cats: string[], picks: QuizPath[], answeredAll: boolean): HTMLElement {
  const box = document.createElement("div");

  box.appendChild(el("p", "eyebrow", "نتیجه آزمون"));
  const heading = picks.length === 1 ? "یک مسیر برای شروع" : `${fa(picks.length)} مسیر برای شروع`;
  box.appendChild(el("h2", "", heading));

  const bandFa = BAND_FA[band] ?? band;
  const catNames = cats.slice(0, 2).map((c) => data.catLabel[c] ?? c);
  const lead = el(
    "p",
    "lead",
    cats.length > 0
      ? `بر اساس پاسخ‌ها، سطح ورود تو «${bandFa}» است و حوزه‌های نزدیک‌ترت ${catNames.join(" و ")}. این مسیرها با همان سطح جور درمی‌آیند تا از نقطه امن شروع کنی.`
      : `بر اساس پاسخ‌ها، سطح ورود تو «${bandFa}» است. این مسیرها با همین سطح جور درمی‌آیند.`,
  );
  box.appendChild(lead);

  const grid = el("div", "path-grid");
  for (const p of picks) {
    const card = document.createElement("a");
    card.className = "path-card quiz-pick";
    card.href = p.href;
    const top = el("div", "card-top");
    top.appendChild(el("span", "code", p.code));
    top.appendChild(el("span", "status", data.catLabel[p.cat] ?? p.cat));
    card.appendChild(top);
    card.appendChild(el("h3", "", p.title));
    const bottom = el("div", "card-bottom");
    bottom.appendChild(el("span", "band", p.bandFa));
    const arrow = el("span", "arrow", "←");
    arrow.setAttribute("aria-hidden", "true");
    bottom.appendChild(arrow);
    card.appendChild(bottom);
    grid.appendChild(card);
  }
  box.appendChild(grid);

  const next = el("div", "quiz-next");
  const note = el(
    "p",
    "muted",
    answeredAll
      ? "این آزمون سلیقه و سطح را تقریباً می‌سنجد، نه استعداد. اگر با مسیر جور نبودی، برگرد و جواب‌ها را عوض کن یا کاتالوگ کامل را ببین."
      : "چند پرسش بی‌پاسخ مانده بود؛ پیشنهادها را با کاتالوگ کامل مقایسه کن.",
  );
  next.appendChild(note);
  const catalog = document.createElement("a");
  catalog.className = "button ghost";
  catalog.href = data.catalog;
  catalog.textContent = "دیدن همه مسیرها";
  next.appendChild(catalog);
  box.appendChild(next);

  return box;
}

quizForm?.addEventListener("change", updateQuizProgress);
quizForm?.addEventListener("reset", () => {
  window.setTimeout(() => {
    updateQuizProgress();
    if (quizResult) {
      quizResult.hidden = true;
      quizResult.replaceChildren();
    }
  }, 0);
});

quizForm?.addEventListener("submit", (event) => {
  event.preventDefault();
  if (!quiz || !quizResult) return;

  const chosen = new Map<string, QuizOption>();
  let answeredAll = true;
  for (const q of quiz.questions) {
    const checked = quizForm.querySelector<HTMLInputElement>(`input[name="${q.id}"]:checked`);
    if (!checked) {
      answeredAll = false;
      continue;
    }
    const index = Number(checked.value);
    const option = q.options[index];
    if (option) chosen.set(q.id, option);
  }
  if (chosen.size === 0) {
    // Nothing selected at all — ask the browser to point at the first field.
    const first = quizForm.querySelector<HTMLInputElement>('input[type="radio"]');
    first?.focus();
    return;
  }

  // Band: the two level questions (options with a `band` field).
  let bandSum = 0;
  let bandCount = 0;
  for (const option of chosen.values()) {
    if (option.band && option.band in BAND_SCORE) {
      bandSum += BAND_SCORE[option.band];
      bandCount += 1;
    }
  }
  const avg = bandCount > 0 ? bandSum / bandCount : 0;
  const band = avg <= 0.5 ? "beginner" : avg <= 1.25 ? "mid" : "advanced";

  // Fields: votes from the category questions.
  const scores: Record<string, number> = {};
  for (const option of chosen.values()) {
    if (option.cat) scores[option.cat] = (scores[option.cat] ?? 0) + 1;
  }
  const order = new Map<string, number>(quiz.catOrder.map((c, i) => [c, i]));
  const cats = Object.keys(scores)
    .filter((c) => (scores[c] ?? 0) > 0)
    .sort((a, b) => (scores[b] ?? 0) - (scores[a] ?? 0) || (order.get(a) ?? 99) - (order.get(b) ?? 99));

  const picks = pickPaths(quiz, band, cats);
  quizResult.replaceChildren(renderQuizResult(quiz, band, cats, picks, answeredAll));
  quizResult.hidden = false;
  const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  quizResult.focus({ preventScroll: true });
  quizResult.scrollIntoView({ behavior: reduceMotion ? "auto" : "smooth", block: "start" });
});

if (quiz) updateQuizProgress();
